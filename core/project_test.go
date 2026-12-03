package core_test

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/joansgarcia/trace/core"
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

func TestUnknownOrRevokedKeyDoesNotResolve(t *testing.T) {
	cases := []struct {
		name string
		key  func(t *testing.T, p *core.Projects) string
	}{
		{
			name: "unknown key",
			key: func(t *testing.T, p *core.Projects) string {
				create(t, p)
				return "not-a-key"
			},
		},
		{
			name: "revoked key",
			key: func(t *testing.T, p *core.Projects) string {
				project, key := create(t, p)
				if err := p.Revoke(t.Context(), project.ID, key.ID); err != nil {
					t.Fatalf("revoke key: %v", err)
				}
				return key.Key
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := core.NewProjects(openDatabase(t, t.TempDir()).Data)

			got, ok, err := p.Resolve(t.Context(), c.key(t, p))

			if err != nil || ok {
				t.Errorf("resolve = %+v %t %v, want not found", got, ok, err)
			}
		})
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
