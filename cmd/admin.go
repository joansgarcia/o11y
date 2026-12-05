package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"golang.org/x/term"

	"github.com/joansgarcia/trace/core"
	"github.com/joansgarcia/trace/migrations"
)

type adminOutput struct {
	ID                string    `json:"id"`
	Email             string    `json:"email"`
	Name              string    `json:"name"`
	CreatedAt         time.Time `json:"created_at"`
	TemporaryPassword bool      `json:"temporary_password"`
}

type adminsOutput struct {
	Admins []adminOutput `json:"admins"`
}

func newAdmin() *cobra.Command {
	admin := &cobra.Command{
		Use:   "admin",
		Short: "Manage the Admins without the web UI",
	}

	admin.AddCommand(newAdminCreate(), newAdminSetPassword(), newAdminList())

	return admin
}

func newAdminCreate() *cobra.Command {
	var (
		dir       string
		name      string
		fromStdin bool
		asJSON    bool
	)

	create := &cobra.Command{
		Use:   "create <email>",
		Short: "Create an Admin, asking for its password",
		Args:  requireOneArg,
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			s, err := openMigratedDir(cmd.Context(), dir)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, s.Close()) }()

			password, err := readPassword(cmd, fromStdin)
			if err != nil {
				return err
			}
			admin, err := core.NewAdmins(s.Data, time.Now).Provision(cmd.Context(), args[0], name, password)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), toAdminOutput(admin))
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Admin %s created\n", admin.Email)
			return err
		},
	}

	addDirFlag(create.Flags(), &dir)
	create.Flags().StringVar(&name, "name", "", "name of the Admin")
	addPasswordStdinFlag(create.Flags(), &fromStdin)
	addJSONFlag(create.Flags(), &asJSON)

	return create
}

func newAdminSetPassword() *cobra.Command {
	var (
		dir       string
		fromStdin bool
		asJSON    bool
	)

	setPassword := &cobra.Command{
		Use:   "set-password <email>",
		Short: "Replace the password of an Admin and end its sessions",
		Args:  requireOneArg,
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			s, err := openMigratedDir(cmd.Context(), dir)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, s.Close()) }()

			password, err := readPassword(cmd, fromStdin)
			if err != nil {
				return err
			}
			admin, err := core.NewAdmins(s.Data, time.Now).SetPassword(cmd.Context(), args[0], password)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), toAdminOutput(admin))
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "password of %s changed and its sessions ended\n", admin.Email)
			return err
		},
	}

	addDirFlag(setPassword.Flags(), &dir)
	addPasswordStdinFlag(setPassword.Flags(), &fromStdin)
	addJSONFlag(setPassword.Flags(), &asJSON)

	return setPassword
}

func newAdminList() *cobra.Command {
	var (
		dir    string
		asJSON bool
	)

	list := &cobra.Command{
		Use:   "list",
		Short: "List the Admins, also while the server runs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) (err error) {
			if err := requireDir(dir); err != nil {
				return err
			}
			s, err := core.OpenReadOnly(dir)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, s.Close()) }()
			if err := checkMigrations(cmd.Context(), s); err != nil {
				return err
			}

			admins, err := core.NewAdmins(s.Data, time.Now).List(cmd.Context())
			if err != nil {
				return err
			}
			output := adminsOutput{Admins: make([]adminOutput, 0, len(admins))}
			for _, admin := range admins {
				output.Admins = append(output.Admins, toAdminOutput(admin))
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), output)
			}
			return printAdmins(cmd.OutOrStdout(), output.Admins)
		},
	}

	addDirFlag(list.Flags(), &dir)
	addJSONFlag(list.Flags(), &asJSON)

	return list
}

func openMigratedDir(ctx context.Context, dir string) (*core.Database, error) {
	if err := requireDir(dir); err != nil {
		return nil, err
	}
	s, err := core.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := checkMigrations(ctx, s); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

func checkMigrations(ctx context.Context, s *core.Database) error {
	schema, err := migrations.Load(migrations.Files)
	if err != nil {
		return err
	}
	return migrations.Check(ctx, s, schema)
}

func readPassword(cmd *cobra.Command, fromStdin bool) (string, error) {
	file, ok := cmd.InOrStdin().(*os.File)
	isTerminal := ok && term.IsTerminal(int(file.Fd()))
	if fromStdin {
		if isTerminal {
			return "", fmt.Errorf("--password-stdin needs a pipe or a file\n\n"+
				"To type the password:\n  %[1]s <email>\n\n"+
				"To take it from another program:\n  <program> | %[1]s <email> --password-stdin", cmd.CommandPath())
		}
		input, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return "", fmt.Errorf("read password: %w", err)
		}
		password := strings.TrimSuffix(strings.TrimSuffix(string(input), "\n"), "\r")
		// The password field of the web UI cannot hold a line break.
		if strings.ContainsAny(password, "\r\n") {
			return "", errors.New("the password on stdin must be a single line")
		}
		return password, nil
	}

	if !isTerminal {
		return "", errors.New("stdin is not a terminal: use --password-stdin")
	}
	password, err := promptSecret(cmd.ErrOrStderr(), file, "Password: ")
	if err != nil {
		return "", err
	}
	repeated, err := promptSecret(cmd.ErrOrStderr(), file, "Repeat password: ")
	if err != nil {
		return "", err
	}
	if password != repeated {
		return "", errors.New("the passwords do not match")
	}
	return password, nil
}

func promptSecret(w io.Writer, terminal *os.File, prompt string) (string, error) {
	if _, err := fmt.Fprint(w, prompt); err != nil {
		return "", err
	}
	secret, err := term.ReadPassword(int(terminal.Fd()))
	// The line break the Operator typed was not echoed either.
	_, _ = fmt.Fprintln(w)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	return string(secret), nil
}

func toAdminOutput(admin core.Admin) adminOutput {
	return adminOutput{ID: admin.ID, Email: admin.Email, Name: admin.Name, CreatedAt: admin.CreatedAt, TemporaryPassword: admin.TemporaryPassword}
}

func printAdmins(w io.Writer, admins []adminOutput) error {
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "EMAIL\tNAME\tCREATED\tTEMPORARY PASSWORD")
	for _, a := range admins {
		temporary := "no"
		if a.TemporaryPassword {
			temporary = "yes"
		}
		_, _ = fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", a.Email, a.Name, a.CreatedAt.Format(time.RFC3339), temporary)
	}
	return table.Flush()
}

func addPasswordStdinFlag(flags *pflag.FlagSet, fromStdin *bool) {
	flags.BoolVar(fromStdin, "password-stdin", false, "read the password from stdin instead of asking for it")
}
