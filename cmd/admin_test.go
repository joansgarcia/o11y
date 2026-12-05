package cmd_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/joansgarcia/trace/apis"
)

const password = "correct horse battery"

type runningServer struct {
	*apis.Server
	stop func()
}

func TestAdminCreateMakesAnAdminThatSignsIn(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir)

	res := executeWithInput(t, password+"\n", "admin", "create", "Ana@Example.com", "--password-stdin", "--dir="+dir)

	assertSuccess(t, res)
	server := startServer(t, dir)
	signIn(t, server, "ana@example.com", password)
}

func TestServeLogsNoInstallationURLAfterAdminCreate(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir)
	createAdmin(t, dir, "ana@example.com")

	output := serve(t, dir)

	if strings.Contains(output, "/bootstrap?token=") {
		t.Errorf("output = %q, want no installation URL", output)
	}
}

func TestAdminSetPasswordRevokesSessions(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir)
	createAdmin(t, dir, "ana@example.com")
	server := startServer(t, dir)
	session := signIn(t, server, "ana@example.com", password)
	server.stop()

	res := executeWithInput(t, "another long password", "admin", "set-password", "ana@example.com", "--password-stdin", "--dir="+dir)

	assertSuccess(t, res)
	server = startServer(t, dir)
	if status := call(t, server, http.MethodGet, "/api/session", nil, session).StatusCode; status != http.StatusUnauthorized {
		t.Errorf("session status = %d, want 401", status)
	}
	signIn(t, server, "ana@example.com", "another long password")
}

func TestAdminListShowsAdmins(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir)
	assertSuccess(t, executeWithInput(t, password, "admin", "create", "ana@example.com", "--name=Ana", "--password-stdin", "--dir="+dir))
	createAdmin(t, dir, "bob@example.com")
	holdDir(t, dir)

	t.Run("as a table", func(t *testing.T) {
		res := execute(t, "admin", "list", "--dir="+dir)

		assertSuccess(t, res)
		lines := strings.Split(strings.TrimSpace(res.Stdout), "\n")
		if len(lines) != 3 || !slices.Equal(strings.Fields(lines[1])[:2], []string{"ana@example.com", "Ana"}) {
			t.Errorf("stdout = %q, want a header and a row per Admin", res.Stdout)
		}
	})
	t.Run("as JSON", func(t *testing.T) {
		res := execute(t, "admin", "list", "--json", "--dir="+dir)

		assertSuccess(t, res)
		var got struct {
			Admins []struct {
				Email string `json:"email"`
				Name  string `json:"name"`
			} `json:"admins"`
		}
		decodeJSON(t, res, &got)
		if len(got.Admins) != 2 || got.Admins[0].Name != "Ana" || got.Admins[1].Email != "bob@example.com" {
			t.Errorf("admins = %+v, want Ana and bob@example.com", got.Admins)
		}
	})
}

func TestAdminCommandsApplyTheRulesOfTheUI(t *testing.T) {
	cases := []struct {
		name     string
		command  string
		email    string
		password string
		want     string
	}{
		{"create with a short password", "create", "bob@example.com", "short", "password: too_short"},
		{"create with a taken email", "create", "ANA@example.com", password, "email: taken"},
		{"create with an invalid email", "create", "bob", password, "email: invalid"},
		{"set a short password", "set-password", "ana@example.com", "short", "password: too_short"},
		{"set the password of nobody", "set-password", "bob@example.com", password, "admin not found"},
	}
	dir := t.TempDir()
	createProjects(t, dir)
	createAdmin(t, dir, "ana@example.com")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := executeWithInput(t, c.password, "admin", c.command, c.email, "--password-stdin", "--dir="+dir)

			assertFailure(t, res, c.want)
		})
	}
}

func TestAdminCreateRefusesPasswordOfSeveralLines(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir)

	res := executeWithInput(t, password+"\n\n", "admin", "create", "ana@example.com", "--password-stdin", "--dir="+dir)

	assertFailure(t, res, "single line")
}

func TestAdminCommandsWithoutEmailShowUsage(t *testing.T) {
	for _, command := range []string{"create", "set-password"} {
		t.Run(command, func(t *testing.T) {
			res := execute(t, "admin", command)

			assertFailure(t, res, command+" <email>")
		})
	}
}

func TestAdminCreateWithoutTerminalAsksForPasswordStdin(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir)

	res := executeWithInput(t, password, "admin", "create", "ana@example.com", "--dir="+dir)

	assertFailure(t, res, "use --password-stdin")
}

func TestAdminCreateExitsWithThreeWhileServerRuns(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir)
	holdDir(t, dir)

	res := executeWithInput(t, password, "admin", "create", "ana@example.com", "--password-stdin", "--dir="+dir)

	if res.Code != 3 {
		t.Errorf("code = %d, want 3; stderr:\n%s", res.Code, res.Stderr)
	}
}

func TestAdminCommandsRefusePendingMigrations(t *testing.T) {
	for _, args := range [][]string{{"create", "ana@example.com"}, {"set-password", "ana@example.com"}, {"list"}} {
		t.Run(args[0], func(t *testing.T) {
			dir := t.TempDir()
			migrateTo(t, dir, 1, 1)

			res := execute(t, append(append([]string{"admin"}, args...), "--dir="+dir)...)

			assertFailure(t, res, "migrations pending")
		})
	}
}

func createAdmin(t *testing.T, dir, email string) {
	t.Helper()

	assertSuccess(t, executeWithInput(t, password, "admin", "create", email, "--password-stdin", "--dir="+dir))
}

// startServer serves dir until the test ends or stop.
func startServer(t *testing.T, dir string) *runningServer {
	t.Helper()

	s := apis.NewServer(apis.Config{Addr: "127.0.0.1:0", DataDir: dir})
	if err := s.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	server := &runningServer{Server: s}
	server.stop = sync.OnceFunc(func() {
		if err := s.Shutdown(context.Background()); err != nil {
			t.Errorf("shut down server: %v", err)
		}
	})
	t.Cleanup(server.stop)
	return server
}

func signIn(t *testing.T, server *runningServer, email, secret string) *http.Cookie {
	t.Helper()

	res := call(t, server, http.MethodPost, "/api/login", map[string]string{"email": email, "password": secret}, nil)
	if res.StatusCode != http.StatusNoContent || len(res.Cookies()) == 0 {
		t.Fatalf("login status = %d, want 204 with a session cookie", res.StatusCode)
	}
	return res.Cookies()[0]
}

func call(t *testing.T, server *runningServer, method, path string, body any, session *http.Cookie) *http.Response {
	t.Helper()

	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, "http://"+server.Addr()+path, strings.NewReader(string(encoded)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if session != nil {
		req.AddCookie(session)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	_ = res.Body.Close()
	return res
}
