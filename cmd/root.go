package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/joansgarcia/trace/core"
	"github.com/joansgarcia/trace/ui"
)

// binary is the product name, used for the binary and the env prefix. It is
// the only place the name appears, so renaming the product is one edit.
const binary = "trace"

const defaultDir = "./trace_data"

// The exit codes of the process besides 0.
const (
	exitError = 1
	// exitLocked means another process, such as a running server, holds
	// the data directory.
	exitLocked = 3
)

// EnvPrefix starts the name of the env variable behind every flag.
var EnvPrefix = strings.ToUpper(binary) + "_"

// NewRoot returns the root command, reporting version on --version along
// with whether the binary embeds the web UI.
//
// Every flag of every command can also be set with an env variable named
// after it (--log-level → TRACE_LOG_LEVEL). A flag on the command line wins
// over its env variable, which wins over the default. An empty env variable
// counts as unset.
func NewRoot(version string) *cobra.Command {
	// Run the env hook below even when a subcommand adds its own
	// PersistentPreRunE; by default cobra runs only the nearest one.
	cobra.EnableTraverseRunHooks = true

	root := &cobra.Command{
		Use:           binary,
		Short:         "Self-hosted engine for capturing, grouping and diagnosing application errors",
		Version:       formatVersion(version),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return applyEnv(cmd.Flags())
		},
	}

	root.AddCommand(newServe(version), newMigrate(), newBackup(), newRestore(), newAdmin(), newProject(), newIngestKey())
	describeEnv(root)

	return root
}

// Execute runs root, reports an error on its stderr, and returns the exit
// code of the process.
func Execute(ctx context.Context, root *cobra.Command) int {
	if err := root.ExecuteContext(ctx); err != nil {
		_, _ = fmt.Fprintln(root.ErrOrStderr(), "error:", err)
		if errors.Is(err, core.ErrLocked) {
			return exitLocked
		}
		return exitError
	}
	return 0
}

func requireArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		err := cobra.ExactArgs(n)(cmd, args)
		if err != nil {
			cmd.PrintErrln(cmd.UsageString())
		}
		return err
	}
}

func requireOneArg(cmd *cobra.Command, args []string) error {
	return requireArgs(1)(cmd, args)
}

func requireFlag(cmd *cobra.Command, flag, value string) error {
	if value != "" {
		return nil
	}
	cmd.PrintErrln(cmd.UsageString())
	return fmt.Errorf("--%s is required", flag)
}

func formatVersion(version string) string {
	if ui.Embedded {
		return version + " (with the web UI embedded)"
	}
	return version + " (without the web UI)"
}

func addDirFlag(flags *pflag.FlagSet, dir *string) {
	flags.StringVar(dir, "dir", defaultDir, "data directory")
}

func addJSONFlag(flags *pflag.FlagSet, asJSON *bool) {
	flags.BoolVar(asJSON, "json", false, "print the output as JSON")
}

func printJSON(w io.Writer, v any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(v)
}

func describeEnv(parent *cobra.Command) {
	for _, cmd := range parent.Commands() {
		cmd.Flags().VisitAll(func(f *pflag.Flag) {
			f.Usage += fmt.Sprintf(" [$%s]", formatEnvName(f))
		})
		describeEnv(cmd)
	}
}

func applyEnv(flags *pflag.FlagSet) error {
	var err error
	flags.VisitAll(func(f *pflag.Flag) {
		if err != nil || f.Changed || f.Name == "help" || f.Name == "version" {
			return
		}
		value, ok := lookupEnv(formatEnvName(f))
		if !ok {
			return
		}
		if setErr := f.Value.Set(value); setErr != nil {
			err = fmt.Errorf("invalid %s %q: %w", formatEnvName(f), value, setErr)
		}
	})
	return err
}

func formatEnvName(f *pflag.Flag) string {
	return EnvPrefix + strings.ToUpper(strings.ReplaceAll(f.Name, "-", "_"))
}

func lookupEnv(name string) (string, bool) {
	value, ok := os.LookupEnv(name)
	return value, ok && value != ""
}

func printTable(w io.Writer, headers []string, rows [][]string) error {
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, strings.Join(headers, "\t"))
	for _, row := range rows {
		_, _ = fmt.Fprintln(table, strings.Join(row, "\t"))
	}
	return table.Flush()
}
