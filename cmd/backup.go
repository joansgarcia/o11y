package cmd

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/joansgarcia/trace/core"
	"github.com/joansgarcia/trace/migrations"
)

type backupOutput struct {
	Path string `json:"path"`
}

func newBackup() *cobra.Command {
	var (
		dir    string
		out    string
		asJSON bool
	)

	backup := &cobra.Command{
		Use:   "backup",
		Short: "Write a verified copy of data.db, also while the server runs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) (err error) {
			if err := requireDir(dir); err != nil {
				return err
			}
			schema, err := migrations.Load(migrations.Files)
			if err != nil {
				return err
			}
			s, err := core.OpenReadOnly(dir)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, s.Close()) }()

			// Pending migrations are fine, but not a newer file.
			if _, err := migrations.Status(cmd.Context(), s, schema); err != nil {
				return err
			}
			path, err := core.Backup(cmd.Context(), s, out, time.Now())
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), backupOutput{Path: path})
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "backup written to %s\n", path)
			return err
		},
	}

	addDirFlag(backup.Flags(), &dir)
	backup.Flags().StringVar(&out, "out", "", "path of the copy (default backups/trace-<UTC>.db in the data directory)")
	addJSONFlag(backup.Flags(), &asJSON)

	return backup
}
