package application

import (
	"context"
	"sync"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/domain"
	domainauth "github.com/starleapstudio/ai-devops/internal/api/domain/auth"
	domainboards "github.com/starleapstudio/ai-devops/internal/api/domain/boards"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/domain/projects"
	"github.com/starleapstudio/ai-devops/internal/api/interfaces"
)

type fakeHasher struct{}

func (fakeHasher) Hash(password string) (string, error) { return "hash:" + password, nil }
func (fakeHasher) Check(hash, password string) bool     { return hash == "hash:"+password }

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

type fakeUsers struct {
	mu      sync.Mutex
	users   map[int64]domainauth.User
	byLogin map[string]int64
	pats    map[int64]domainauth.PAT
	patHash map[string]int64
	next    int64
	nextPAT int64
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{
		users: map[int64]domainauth.User{}, byLogin: map[string]int64{},
		pats: map[int64]domainauth.PAT{}, patHash: map[string]int64{},
	}
}

func (f *fakeUsers) CreateUser(_ context.Context, username, email, displayName, passwordHash string) (domainauth.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.byLogin[username]; ok {
		return domainauth.User{}, domain.ErrConflict
	}
	f.next++
	u := domainauth.User{ID: f.next, Username: username, Email: email, DisplayName: displayName, PasswordHash: passwordHash, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	f.users[u.ID] = u
	f.byLogin[username] = u.ID
	f.byLogin[email] = u.ID
	return u, nil
}

func (f *fakeUsers) GetUserByID(_ context.Context, id int64) (domainauth.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[id]
	if !ok {
		return domainauth.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (f *fakeUsers) GetUserByLogin(_ context.Context, login string) (domainauth.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byLogin[login]
	if !ok {
		return domainauth.User{}, domain.ErrNotFound
	}
	return f.users[id], nil
}

func (f *fakeUsers) UpdateUser(ctx context.Context, id int64, displayName, email string) (domainauth.User, error) {
	u, err := f.GetUserByID(ctx, id)
	if err != nil {
		return domainauth.User{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if displayName != "" {
		u.DisplayName = displayName
	}
	if email != "" {
		u.Email = email
	}
	f.users[id] = u
	return u, nil
}

func (f *fakeUsers) CreatePAT(_ context.Context, userID int64, name, tokenHash, tokenPrefix string, scopes []string, expiresAt *time.Time) (domainauth.PAT, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextPAT++
	p := domainauth.PAT{ID: f.nextPAT, Name: name, TokenPrefix: tokenPrefix, Scopes: scopes, ExpiresAt: expiresAt, CreatedAt: time.Now()}
	f.pats[p.ID] = p
	f.patHash[tokenHash] = p.ID
	_ = userID
	return p, nil
}

func (f *fakeUsers) ListPATs(_ context.Context, userID int64) ([]domainauth.PAT, error) {
	_ = userID
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []domainauth.PAT
	for _, p := range f.pats {
		out = append(out, p)
	}
	return out, nil
}

func (f *fakeUsers) GetPAT(_ context.Context, userID, id int64) (domainauth.PAT, error) {
	_ = userID
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.pats[id]
	if !ok {
		return domainauth.PAT{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *fakeUsers) DeletePAT(_ context.Context, userID, id int64) error {
	_ = userID
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.pats[id]; !ok {
		return domain.ErrNotFound
	}
	delete(f.pats, id)
	return nil
}

func (f *fakeUsers) FindUserByPAT(_ context.Context, tokenHash string) (domainauth.User, domainauth.PAT, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	pid, ok := f.patHash[tokenHash]
	if !ok {
		return domainauth.User{}, domainauth.PAT{}, domain.ErrNotFound
	}
	p := f.pats[pid]
	for _, u := range f.users {
		return u, p, nil
	}
	return domainauth.User{}, domainauth.PAT{}, domain.ErrNotFound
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

type fakeBoards struct {
	items map[int64]domainboards.WorkItem
	next  int64
	links map[int64][]int64
}

func newFakeBoards() *fakeBoards {
	return &fakeBoards{items: map[int64]domainboards.WorkItem{}, links: map[int64][]int64{}}
}

func (f *fakeBoards) ListWorkItems(_ context.Context, projectID int64, _ interfaces.BoardListFilter) ([]domainboards.WorkItem, error) {
	var out []domainboards.WorkItem
	for _, wi := range f.items {
		if wi.ProjectID == projectID {
			out = append(out, wi)
		}
	}
	return out, nil
}

func (f *fakeBoards) CreateWorkItem(_ context.Context, projectID, createdBy int64, typ domainboards.WorkItemType, title, description string, state domainboards.WorkItemState, assigneeID, iterationID, versionID *int64, priority int) (domainboards.WorkItem, error) {
	f.next++
	wi := domainboards.WorkItem{ID: f.next, ProjectID: projectID, Type: typ, Title: title, Description: description, State: state, AssigneeID: assigneeID, IterationID: iterationID, VersionID: versionID, Priority: priority, CreatedBy: createdBy, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	f.items[wi.ID] = wi
	return wi, nil
}

func (f *fakeBoards) GetWorkItem(_ context.Context, projectID, id int64) (domainboards.WorkItem, error) {
	wi, ok := f.items[id]
	if !ok || wi.ProjectID != projectID {
		return domainboards.WorkItem{}, domain.ErrNotFound
	}
	return wi, nil
}

func (f *fakeBoards) PatchWorkItem(_ context.Context, projectID, id int64, patch interfaces.BoardPatch) (domainboards.WorkItem, error) {
	wi, err := f.GetWorkItem(context.Background(), projectID, id)
	if err != nil {
		return domainboards.WorkItem{}, err
	}
	if patch.Title != nil {
		wi.Title = *patch.Title
	}
	if patch.Description != nil {
		wi.Description = *patch.Description
	}
	if patch.State != nil {
		wi.State = domainboards.WorkItemState(*patch.State)
	}
	f.items[id] = wi
	return wi, nil
}

func (f *fakeBoards) ListLinks(_ context.Context, workItemID int64) ([]interfaces.WorkItemLink, error) {
	return nil, nil
}

func (f *fakeBoards) SyncHashLinks(_ context.Context, workItemID int64, ids []int64) error {
	f.links[workItemID] = ids
	return nil
}

func (f *fakeBoards) ListIterations(_ context.Context, projectID int64) ([]interfaces.Iteration, error) {
	return []interfaces.Iteration{}, nil
}
func (f *fakeBoards) CreateIteration(_ context.Context, projectID int64, name string) (interfaces.Iteration, error) {
	return interfaces.Iteration{ID: 1, Name: name}, nil
}
func (f *fakeBoards) ListVersions(_ context.Context, projectID int64) ([]interfaces.Version, error) {
	return []interfaces.Version{}, nil
}
func (f *fakeBoards) CreateVersion(_ context.Context, projectID int64, name string) (interfaces.Version, error) {
	return interfaces.Version{ID: 1, Name: name}, nil
}
