package cmd_test

import (
	"context"
	"net"
	"testing"

	"github.com/joansgarcia/o11y/apis"
)

func TestHealthcheckPassesAgainstHealthyServer(t *testing.T) {
	addr := startServer(t, t.TempDir()).Addr()

	res := execute(t, "healthcheck", "--http="+addr)

	assertSuccess(t, res)
}

func TestHealthcheckReadsAddrFromEnv(t *testing.T) {
	t.Setenv("O11Y_HTTP", startServer(t, t.TempDir()).Addr())

	res := execute(t, "healthcheck")

	assertSuccess(t, res)
}

func TestHealthcheckFailsWithoutServer(t *testing.T) {
	addr := freeAddr(t)

	res := execute(t, "healthcheck", "--http="+addr)

	assertFailure(t, res, addr)
}

func TestHealthcheckFailsAgainstUnavailableServer(t *testing.T) {
	server := startBrokenServer(t)

	res := execute(t, "healthcheck", "--http="+server.Addr())

	assertFailure(t, res, "503 Service Unavailable")
}

// startBrokenServer starts a server whose data.db is unreachable, so its
// /api/health answers 503.
func startBrokenServer(t *testing.T) *apis.Server {
	t.Helper()

	server := apis.NewServer(apis.Config{Addr: "127.0.0.1:0", DataDir: t.TempDir()})
	if err := server.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	// Shutdown fails to checkpoint the closed database, which is expected.
	t.Cleanup(func() { _ = server.Shutdown(context.Background()) })
	if err := server.Database().Data.Write.Close(); err != nil {
		t.Fatalf("close data.db: %v", err)
	}
	return server
}

func freeAddr(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}
	return addr
}
