package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/joansgarcia/o11y/core/engine"
)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

type projectOutput struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type projectCreateOutput struct {
	Project projectOutput `json:"project"`
	Key     keyOutput     `json:"key"`
}

type projectListOutput struct {
	Projects []projectOutput `json:"projects"`
}

func newProject() *cobra.Command {
	project := &cobra.Command{
		Use:   "project",
		Short: "Create and list Projects",
	}

	project.AddCommand(newProjectCreate(), newProjectList())

	return project
}

func newProjectCreate() *cobra.Command {
	var (
		dir    string
		name   string
		slug   string
		asJSON bool
	)

	create := &cobra.Command{
		Use:   "create",
		Short: "Create a Project and print its default Ingest Key",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) (err error) {
			if err := requireFlag(cmd, "name", name); err != nil {
				return err
			}
			if slug == "" {
				slug = slugFrom(name)
			}
			s, err := openMigratedDir(cmd.Context(), dir)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, s.Close()) }()

			project, key, err := engine.NewProjects(s.Data).Create(cmd.Context(), name, slug)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), projectCreateOutput{Project: toProjectOutput(project), Key: toKeyOutput(key)})
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), key.Key)
			return err
		},
	}

	addDirFlag(create.Flags(), &dir)
	create.Flags().StringVar(&name, "name", "", "name of the Project")
	create.Flags().StringVar(&slug, "slug", "", "slug of the Project (default: the name in lowercase, with dashes)")
	addJSONFlag(create.Flags(), &asJSON)

	return create
}

func newProjectList() *cobra.Command {
	var (
		dir    string
		asJSON bool
	)

	list := &cobra.Command{
		Use:   "list",
		Short: "List the Projects",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) (err error) {
			s, err := openMigratedDir(cmd.Context(), dir)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, s.Close()) }()

			projects, err := engine.NewProjects(s.Data).List(cmd.Context())
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), projectListOutput{Projects: toProjectOutputs(projects)})
			}
			return printProjects(cmd.OutOrStdout(), projects)
		},
	}

	addDirFlag(list.Flags(), &dir)
	addJSONFlag(list.Flags(), &asJSON)

	return list
}

func findProject(ctx context.Context, projects *engine.Projects, slug string) (engine.Project, error) {
	all, err := projects.List(ctx)
	if err != nil {
		return engine.Project{}, err
	}
	for _, p := range all {
		if p.Slug == slug {
			return p, nil
		}
	}
	return engine.Project{}, fmt.Errorf("%w: %s", engine.ErrProjectNotFound, slug)
}

func slugFrom(name string) string {
	return strings.Trim(nonSlugChars.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-"), "-")
}

func printProjects(w io.Writer, projects []engine.Project) error {
	rows := make([][]string, 0, len(projects))
	for _, p := range projects {
		rows = append(rows, []string{p.Slug, p.Name})
	}
	return printTable(w, []string{"SLUG", "NAME"}, rows)
}

func toProjectOutput(project engine.Project) projectOutput {
	return projectOutput{ID: project.ID, Name: project.Name, Slug: project.Slug}
}

func toProjectOutputs(projects []engine.Project) []projectOutput {
	items := make([]projectOutput, len(projects))
	for i, project := range projects {
		items[i] = toProjectOutput(project)
	}
	return items
}
