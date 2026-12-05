package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/joansgarcia/trace/core"
	"github.com/joansgarcia/trace/migrations"
)

type restoreOutput struct {
	// Previous is empty if there was no data.db to keep.
	Previous string `json:"previous"`
}

func newRestore() *cobra.Command {
	var (
		dir    string
		asJSON bool
	)

	restore := &cobra.Command{
		Use:   "restore <file>",
		Short: "Replace data.db with a backup, keeping the previous one",
		Args: func(cmd *cobra.Command, args []string) error {
			err := cobra.ExactArgs(1)(cmd, args)
			if err != nil {
				cmd.PrintErrln(cmd.UsageString())
			}
			return err
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireDir(dir); err != nil {
				return err
			}
			schema, err := migrations.Load(migrations.Files)
			if err != nil {
				return err
			}
			latest := core.SchemaVersions{Ingest: len(schema.Ingest), Data: len(schema.Data)}
			previous, err := core.Restore(cmd.Context(), dir, args[0], latest, time.Now())
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), restoreOutput{Previous: previous})
			}
			message := fmt.Sprintf("%s restored from %s", core.DataFile, args[0])
			if previous != "" {
				message += "; the previous one is at " + previous
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), message)
			return err
		},
	}

	addDirFlag(restore.Flags(), &dir)
	addJSONFlag(restore.Flags(), &asJSON)

	return restore
}
