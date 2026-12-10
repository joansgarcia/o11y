package cmd

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/joansgarcia/o11y/core"
	"github.com/joansgarcia/o11y/migrations"
)

type restoreOutput struct {
	Source string `json:"source"`
	// Previous is empty if there was no data.db to keep.
	Previous string `json:"previous"`
}

func newRestore() *cobra.Command {
	var (
		dir    string
		undo   bool
		asJSON bool
	)

	restore := &cobra.Command{
		Use:   "restore <file> | --undo",
		Short: "Replace data.db with a backup, keeping the previous one",
		Args: func(cmd *cobra.Command, args []string) error {
			if undo && len(args) > 0 {
				cmd.PrintErrln(cmd.UsageString())
				return errors.New("--undo takes no <file>")
			}
			if undo {
				return nil
			}
			return requireOneArg(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireDir(dir); err != nil {
				return err
			}
			var source string
			if undo {
				latest, err := findLatestPreRestore(cmd.Context(), dir)
				if err != nil {
					return err
				}
				source = latest
			} else {
				source = args[0]
			}
			schema, err := migrations.Load(migrations.Files)
			if err != nil {
				return err
			}
			latest := core.SchemaVersions{Ingest: len(schema.Ingest), Data: len(schema.Data)}
			previous, err := core.Restore(cmd.Context(), dir, source, latest, time.Now())
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), restoreOutput{Source: source, Previous: previous})
			}
			message := fmt.Sprintf("%s restored from %s", core.DataFile, source)
			if previous != "" {
				message += "; the previous one is at " + previous
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), message)
			return err
		},
	}

	addDirFlag(restore.Flags(), &dir)
	restore.Flags().BoolVar(&undo, "undo", false, "restore the newest backups/pre-restore-*.db, undoing the last restore")
	addJSONFlag(restore.Flags(), &asJSON)

	return restore
}

func findLatestPreRestore(ctx context.Context, dir string) (string, error) {
	backups, err := core.ListBackups(ctx, dir)
	if err != nil {
		return "", err
	}
	for _, b := range backups {
		if b.Kind == core.BackupKindPreRestore {
			return b.Path, nil
		}
	}
	return "", errors.New("nothing to undo: backups/ has no pre-restore-*.db")
}
