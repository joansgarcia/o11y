package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/joansgarcia/trace/core"
)

type keyOutput struct {
	ID         string     `json:"id"`
	Label      string     `json:"label"`
	Key        string     `json:"key,omitempty"`
	LastDigits string     `json:"last_digits"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

type keyRow struct {
	Project string `json:"project"`
	keyOutput
}

type keyListOutput struct {
	Keys []keyRow `json:"keys"`
}

func newIngestKey() *cobra.Command {
	ingestKey := &cobra.Command{
		Use:   "ingest-key",
		Short: "Create, list and revoke the Ingest Keys of a Project",
	}

	ingestKey.AddCommand(newIngestKeyCreate(), newIngestKeyList(), newIngestKeyRevoke())

	return ingestKey
}

func newIngestKeyCreate() *cobra.Command {
	var (
		dir    string
		label  string
		asJSON bool
	)

	create := &cobra.Command{
		Use:   "create <project-slug>",
		Short: "Create an Ingest Key and print it, once",
		Args:  requireArgs(1),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			if err := requireFlag(cmd, "label", label); err != nil {
				return err
			}
			s, err := openMigratedDir(cmd.Context(), dir)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, s.Close()) }()

			projects := core.NewProjects(s.Data)
			project, err := findProject(cmd.Context(), projects, args[0])
			if err != nil {
				return err
			}
			key, err := projects.CreateKey(cmd.Context(), project.ID, label)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), toKeyOutput(key))
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), key.Key)
			return err
		},
	}

	addDirFlag(create.Flags(), &dir)
	create.Flags().StringVar(&label, "label", "", "label of the Ingest Key")
	addJSONFlag(create.Flags(), &asJSON)

	return create
}

func newIngestKeyList() *cobra.Command {
	var (
		dir    string
		asJSON bool
	)

	list := &cobra.Command{
		Use:   "list [project-slug]",
		Short: "List the active Ingest Keys, of every Project or of one, with their last digits only",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			s, err := openMigratedDir(cmd.Context(), dir)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, s.Close()) }()

			rows, err := listKeyRows(cmd.Context(), core.NewProjects(s.Data), args)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), keyListOutput{Keys: rows})
			}
			return printKeys(cmd.OutOrStdout(), rows)
		},
	}

	addDirFlag(list.Flags(), &dir)
	addJSONFlag(list.Flags(), &asJSON)

	return list
}

func newIngestKeyRevoke() *cobra.Command {
	var dir string

	revoke := &cobra.Command{
		Use:   "revoke <project-slug> <key-id>",
		Short: "Revoke an Ingest Key by its ID, as listed by ingest-key list",
		Args:  requireArgs(2),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			s, err := openMigratedDir(cmd.Context(), dir)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, s.Close()) }()

			projects := core.NewProjects(s.Data)
			project, err := findProject(cmd.Context(), projects, args[0])
			if err != nil {
				return err
			}
			if err := projects.Revoke(cmd.Context(), project.ID, args[1]); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "ingest key %s revoked\n", args[1])
			return err
		},
	}

	addDirFlag(revoke.Flags(), &dir)

	return revoke
}

func toKeyOutput(key core.IngestKey) keyOutput {
	item := toKeyOutputWithoutKey(key)
	item.Key = key.Key
	return item
}

func toKeyOutputs(keys []core.IngestKey) []keyOutput {
	items := make([]keyOutput, len(keys))
	for i, key := range keys {
		items[i] = toKeyOutputWithoutKey(key)
	}
	return items
}

func toKeyOutputWithoutKey(key core.IngestKey) keyOutput {
	item := keyOutput{ID: key.ID, Label: key.Label, LastDigits: key.LastDigits, CreatedAt: key.CreatedAt}
	if !key.LastUsedAt.IsZero() {
		item.LastUsedAt = &key.LastUsedAt
	}
	return item
}

func printKeys(w io.Writer, rows []keyRow) error {
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "PROJECT\tID\tLABEL\tKEY\tCREATED\tLAST USED")
	for _, row := range rows {
		lastUsed := "never"
		if row.LastUsedAt != nil {
			lastUsed = row.LastUsedAt.Format(time.RFC3339)
		}
		_, _ = fmt.Fprintf(table, "%s\t%s\t%s\t%s%s\t%s\t%s\n", row.Project, row.ID, row.Label, core.KeyPrefix, "****"+row.LastDigits, row.CreatedAt.Format(time.RFC3339), lastUsed)
	}
	return table.Flush()
}

func listKeyRows(ctx context.Context, projects *core.Projects, args []string) ([]keyRow, error) {
	selected, err := selectProjects(ctx, projects, args)
	if err != nil {
		return nil, err
	}
	rows := []keyRow{}
	for _, project := range selected {
		keys, err := projects.ListKeys(ctx, project.ID)
		if err != nil {
			return nil, err
		}
		for _, key := range keys {
			rows = append(rows, keyRow{Project: project.Slug, keyOutput: toKeyOutputWithoutKey(key)})
		}
	}
	return rows, nil
}

func selectProjects(ctx context.Context, projects *core.Projects, args []string) ([]core.Project, error) {
	if len(args) == 1 {
		project, err := findProject(ctx, projects, args[0])
		if err != nil {
			return nil, err
		}
		return []core.Project{project}, nil
	}
	return projects.List(ctx)
}
