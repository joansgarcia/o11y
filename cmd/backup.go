package cmd

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/joansgarcia/o11y/core"
	"github.com/joansgarcia/o11y/migrations"
)

type backupOutput struct {
	Path string `json:"path"`
}

type backupListOutput struct {
	Backups []backupFileOutput `json:"backups"`
}

type backupFileOutput struct {
	Path      string    `json:"path"`
	Kind      string    `json:"kind"`
	CreatedAt time.Time `json:"created_at"`
	// Projects and Issues are null if the file cannot be read.
	Projects *int  `json:"projects"`
	Issues   *int  `json:"issues"`
	Size     int64 `json:"size"`
}

type backupPruneOutput struct {
	Removed []string `json:"removed"`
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
	backup.Flags().StringVar(&out, "out", "", "path of the copy (default backups/o11y-<UTC>.db in the data directory)")
	addJSONFlag(backup.Flags(), &asJSON)
	backup.AddCommand(newBackupList(), newBackupPrune())

	return backup
}

func newBackupList() *cobra.Command {
	var (
		dir    string
		asJSON bool
	)

	list := &cobra.Command{
		Use:   "list",
		Short: "List the copies in backups/, newest first, also while the server runs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(dir); err != nil {
				return err
			}
			backups, err := core.ListBackups(cmd.Context(), dir)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), backupListOutput{Backups: toBackupFileOutputs(backups)})
			}
			return printBackups(cmd.OutOrStdout(), backups)
		},
	}

	addDirFlag(list.Flags(), &dir)
	addJSONFlag(list.Flags(), &asJSON)

	return list
}

func newBackupPrune() *cobra.Command {
	var (
		dir    string
		keep   int
		asJSON bool
	)

	prune := &cobra.Command{
		Use:   "prune --keep <n>",
		Short: "Delete all but the n newest pre-restore copies in backups/",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("keep") {
				cmd.PrintErrln(cmd.UsageString())
				return errors.New("--keep is required")
			}
			if err := requireDir(dir); err != nil {
				return err
			}
			removed, err := core.PrunePreRestores(cmd.Context(), dir, keep)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), backupPruneOutput{Removed: append([]string{}, removed...)})
			}
			for _, path := range removed {
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), "removed", path); err != nil {
					return err
				}
			}
			return nil
		},
	}

	addDirFlag(prune.Flags(), &dir)
	prune.Flags().IntVar(&keep, "keep", 0, "how many of the newest pre-restore copies to keep")
	addJSONFlag(prune.Flags(), &asJSON)

	return prune
}

func toBackupFileOutputs(backups []core.BackupFile) []backupFileOutput {
	items := make([]backupFileOutput, len(backups))
	for i, b := range backups {
		items[i] = backupFileOutput{Path: b.Path, Kind: string(b.Kind), CreatedAt: b.CreatedAt, Size: b.Size}
		if b.Contents != nil {
			items[i].Projects = &b.Contents.Projects
			items[i].Issues = &b.Contents.Issues
		}
	}
	return items
}

func printBackups(w io.Writer, backups []core.BackupFile) error {
	rows := make([][]string, 0, len(backups))
	for _, b := range backups {
		projects, issues := "?", "?"
		if b.Contents != nil {
			projects, issues = strconv.Itoa(b.Contents.Projects), strconv.Itoa(b.Contents.Issues)
		}
		rows = append(rows, []string{
			b.CreatedAt.Format(time.DateTime),
			string(b.Kind),
			projects,
			issues,
			formatSize(b.Size),
			filepath.Base(b.Path),
		})
	}
	return printTable(w, []string{"CREATED (UTC)", "KIND", "PROJECTS", "ISSUES", "SIZE", "FILE"}, rows)
}

func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	size, exp := float64(bytes)/unit, 0
	for size >= unit && exp < 3 {
		size /= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", size, "KMGT"[exp])
}
