package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/crypto"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/fakes"
)

func TestSecretsService_CRUDAndDecrypt(t *testing.T) {
	prepo := fakes.NewFakeProjects()
	ps := NewProjectsService(prepo)
	p, _ := ps.Create(context.Background(), 1, "demo", "Demo", "")
	_ = prepo.AddMember(context.Background(), p.ID, 2, "developer")
	box, err := crypto.NewSecretBox("test-key")
	if err != nil {
		t.Fatal(err)
	}
	svc := NewSecretsService(ps, prepo, box)

	if _, err := svc.Upsert(context.Background(), "demo", 2, "API_TOKEN", "s3cret"); err != domain.ErrForbidden {
		t.Fatal("non-admin", err)
	}
	meta, err := svc.Upsert(context.Background(), "demo", 1, "API_TOKEN", "s3cret")
	if err != nil || meta.Name != "API_TOKEN" {
		t.Fatal(err, meta)
	}
	list, err := svc.List(context.Background(), "demo", 1)
	if err != nil || len(list) != 1 {
		t.Fatal(err, list)
	}
	m, err := svc.PlaintextMap(context.Background(), p.ID)
	if err != nil || m["API_TOKEN"] != "s3cret" {
		t.Fatal(err, m)
	}
	vals, err := svc.PlaintextValues(context.Background(), p.ID)
	if err != nil || len(vals) != 1 || vals[0] != "s3cret" {
		t.Fatal(err, vals)
	}
	if _, err := svc.Upsert(context.Background(), "demo", 1, "bad-name", "x"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	pid, err := svc.ResolveProjectID(context.Background(), "demo")
	if err != nil || pid != p.ID {
		t.Fatal(pid, err)
	}
	if _, err := svc.ResolveProjectID(context.Background(), "nope"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	var nilSvc *SecretsService
	if m, err := nilSvc.PlaintextMap(context.Background(), p.ID); err != nil || len(m) != 0 {
		t.Fatal(m, err)
	}
	if _, err := (&SecretsService{}).ResolveProjectID(context.Background(), "demo"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if err := svc.Delete(context.Background(), "demo", 1, "API_TOKEN"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(context.Background(), "demo", 1, "missing"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if err := svc.Delete(context.Background(), "demo", 2, "x"); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := svc.List(context.Background(), "missing", 1); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}
