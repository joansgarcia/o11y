package core_test

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/joansgarcia/o11y/core"
)

func TestCreatedKeyResolvesToItsProject(t *testing.T) {
	p := core.NewProjects(openDatabase(t, t.TempDir()).Data)
	project, key := create(t, p)

	got, ok, err := p.Resolve(t.Context(), key.Key)

	if err != nil || !ok || !reflect.DeepEqual(got, project) {
		t.Errorf("resolve = %+v %t %v, want %+v true nil", got, ok, err, project)
	}
	if _, err := uuid.Parse(project.ID); err != nil {
		t.Errorf("project id = %q, want a UUID", project.ID)
	}
}

func create(t *testing.T, p *core.Projects) (core.Project, core.IngestKey) {
	t.Helper()

	project, key, err := p.Create(t.Context(), "checkout", "checkout")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project, key
}
