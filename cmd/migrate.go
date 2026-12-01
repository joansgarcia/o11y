package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/joansgarcia/trace/core"
	"github.com/joansgarcia/trace/migrations"
)

type migrateOutput struct {
	Files []migratedFile `json:"files"`
}

type migratedFile struct {
	File string `json:"file"`
	From int    `json:"from"`
	To   int    `json:"to"`
}

type statusOutput struct {
	Files []migrations.Version `json:"files"`
}

func newMigrate() *cobra.Command {
	migrate := &cobra.Command{
		Use:   "migrate",
		Short: "Apply or inspect the schema migrations of the data directory",
	}

	migrate.AddCommand(newMigrateApply(), newMigrateStatus())

	return migrate
}

func newMigrateApply() *cobra.Command {
	var (
		dir    string
		asJSON bool
	)

	apply := &cobra.Command{
		Use:   "apply",
		Short: "Apply the pending schema migrations, after backing up data.db",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) (err error) {
			// Unlike serve, apply never creates the directory, so a
			// mistyped --dir fails instead of migrating a new, empty one.
			if err := requireDir(dir); err != nil {
				return err
			}
			schema, err := migrations.Load(migrations.Files)
			if err != nil {
				return err
			}
			s, err := core.Open(dir)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, s.Close()) }()

			versions, err := migrations.Status(cmd.Context(), s, schema)
			if err != nil {
				return err
			}
			if err := migrations.Apply(cmd.Context(), s, schema); err != nil {
				return err
			}

			output := migrateOutput{Files: make([]migratedFile, 0, len(versions))}
			for _, v := range versions {
				output.Files = append(output.Files, migratedFile{File: v.File, From: v.Current, To: v.Expected})
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), output)
			}
			return printMigrated(cmd.OutOrStdout(), output.Files)
		},
	}

	addDirFlag(apply.Flags(), &dir)
	addJSONFlag(apply.Flags(), &asJSON)

	return apply
}

func newMigrateStatus() *cobra.Command {
	var (
		dir    string
		asJSON bool
	)

	status := &cobra.Command{
		Use:   "status",
		Short: "Show the current and expected schema version of each file",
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

			versions, err := migrations.Status(cmd.Context(), s, schema)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), statusOutput{Files: versions})
			}
			return printStatus(cmd.OutOrStdout(), versions)
		},
	}

	addDirFlag(status.Flags(), &dir)
	addJSONFlag(status.Flags(), &asJSON)

	return status
}

func requireDir(dir string) error {
	_, err := os.Stat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("data directory %s does not exist", dir)
	}
	return err
}

func printMigrated(w io.Writer, files []migratedFile) error {
	for _, f := range files {
		var err error
		if f.From == f.To {
			_, err = fmt.Fprintf(w, "%s: up to date at version %d\n", f.File, f.To)
		} else {
			_, err = fmt.Fprintf(w, "%s: migrated from version %d to %d\n", f.File, f.From, f.To)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func printStatus(w io.Writer, versions []migrations.Version) error {
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "FILE\tCURRENT\tEXPECTED")
	for _, v := range versions {
		_, _ = fmt.Fprintf(table, "%s\t%d\t%d\n", v.File, v.Current, v.Expected)
	}
	return table.Flush()
}
