package application

import (
	"context"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
)

type fakeTokens struct{ n int }

func (t *fakeTokens) Hash(plaintext string) string { return "h:" + plaintext }
func (t *fakeTokens) NewPAT() (string, string, string, error) {
	t.n++
	p := "aidp_testtoken" + string(rune('0'+t.n))
	return p, "h:" + p, p[:12], nil
}
func (t *fakeTokens) NewAgentToken(prefix string) (string, string, string, error) {
	p := prefix + "agenttoken"
	return p, "h:" + p, p[:12], nil
}

type fakeProjects struct {
	projects map[string]domainprojects.Project
	members  map[int64]map[int64]domainprojects.Role
	users    map[string]int64
	next     int64
}

func newFakeProjects() *fakeProjects {
	return &fakeProjects{
		projects: map[string]domainprojects.Project{},
		members:  map[int64]map[int64]domainprojects.Role{},
		users:    map[string]int64{"alice": 1},
	}
}

func (f *fakeProjects) ListForUser(_ context.Context, userID int64) ([]domainprojects.Project, error) {
	var out []domainprojects.Project
	for _, p := range f.projects {
		if role, ok := f.members[p.ID][userID]; ok {
			p.MyRole = role
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeProjects) Create(_ context.Context, userID int64, key, name, description string) (domainprojects.Project, error) {
	if _, ok := f.projects[key]; ok {
		return domainprojects.Project{}, domain.ErrConflict
	}
	f.next++
	p := domainprojects.Project{ID: f.next, Key: key, Name: name, Description: description, CreatedAt: time.Now(), MyRole: domainprojects.RoleAdmin}
	f.projects[key] = p
	f.members[p.ID] = map[int64]domainprojects.Role{userID: domainprojects.RoleAdmin}
	return p, nil
}

func (f *fakeProjects) GetByKeyForUser(_ context.Context, key string, userID int64) (domainprojects.Project, error) {
	p, ok := f.projects[key]
	if !ok {
		return domainprojects.Project{}, domain.ErrNotFound
	}
	role, ok := f.members[p.ID][userID]
	if !ok {
		return domainprojects.Project{}, domain.ErrNotFound
	}
	p.MyRole = role
	return p, nil
}

func (f *fakeProjects) GetByKey(_ context.Context, key string) (domainprojects.Project, error) {
	p, ok := f.projects[key]
	if !ok {
		return domainprojects.Project{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *fakeProjects) Update(ctx context.Context, key string, name, description *string) (domainprojects.Project, error) {
	p, err := f.GetByKey(ctx, key)
	if err != nil {
		return domainprojects.Project{}, err
	}
	if name != nil {
		p.Name = *name
	}
	if description != nil {
		p.Description = *description
	}
	f.projects[key] = p
	return p, nil
}

func (f *fakeProjects) ListMembers(_ context.Context, projectID int64) ([]domainprojects.Member, error) {
	var out []domainprojects.Member
	for uid, role := range f.members[projectID] {
		out = append(out, domainprojects.Member{UserID: uid, Username: "u", Role: role})
	}
	return out, nil
}

func (f *fakeProjects) AddMember(_ context.Context, projectID, userID int64, role domainprojects.Role) error {
	if f.members[projectID] == nil {
		f.members[projectID] = map[int64]domainprojects.Role{}
	}
	f.members[projectID][userID] = role
	return nil
}

func (f *fakeProjects) UpdateMemberRole(_ context.Context, projectID, userID int64, role domainprojects.Role) error {
	return f.AddMember(context.Background(), projectID, userID, role)
}

func (f *fakeProjects) RemoveMember(_ context.Context, projectID, userID int64) error {
	delete(f.members[projectID], userID)
	return nil
}

func (f *fakeProjects) RoleOf(_ context.Context, projectID, userID int64) (domainprojects.Role, error) {
	role, ok := f.members[projectID][userID]
	if !ok {
		return "", domain.ErrForbidden
	}
	return role, nil
}

func (f *fakeProjects) FindUserIDByUsername(_ context.Context, username string) (int64, error) {
	id, ok := f.users[username]
	if !ok {
		return 0, domain.ErrNotFound
	}
	return id, nil
}

