package cmd

import (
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

type keyListOutput struct {
	Keys []keyOutput `json:"keys"`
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
		Args:  requireOneArg,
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
	_ = create.MarkFlagRequired("label")

	return create
}

func newIngestKeyList() *cobra.Command {
	var (
		dir    string
		asJSON bool
	)

	list := &cobra.Command{
		Use:   "list <project-slug>",
		Short: "List the active Ingest Keys of a Project, with their last digits only",
		Args:  requireOneArg,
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
			keys, err := projects.ListKeys(cmd.Context(), project.ID)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), keyListOutput{Keys: toKeyOutputs(keys)})
			}
			return printKeys(cmd.OutOrStdout(), keys)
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
		Args:  cobra.ExactArgs(2),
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

func printKeys(w io.Writer, keys []core.IngestKey) error {
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "ID\tLABEL\tKEY\tCREATED\tLAST USED")
	for _, key := range keys {
		lastUsed := "never"
		if !key.LastUsedAt.IsZero() {
			lastUsed = key.LastUsedAt.Format(time.RFC3339)
		}
		_, _ = fmt.Fprintf(table, "%s\t%s\t%s%s\t%s\t%s\n", key.ID, key.Label, core.KeyPrefix, "****"+key.LastDigits, key.CreatedAt.Format(time.RFC3339), lastUsed)
	}
	return table.Flush()
}
