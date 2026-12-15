package interfaces

import (
	"context"
	"time"

	domainauth "github.com/starleapstudio/ai-devops/internal/api/domain/auth"
	domainboards "github.com/starleapstudio/ai-devops/internal/api/domain/boards"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/domain/projects"
)

// --- outbound crypto ---

type PasswordHasher interface {
	Hash(password string) (string, error)
	Check(hash, password string) bool
}

type TokenHasher interface {
	Hash(plaintext string) string
	NewPAT() (plaintext, hash, prefix string, err error)
	NewAgentToken(prefix string) (plaintext, hash, displayPrefix string, err error)
}

type SessionIssuer interface {
	IssueCookie(w ResponseWriter, userID int64) error
	ClearCookie(w ResponseWriter)
	ParseRequest(r Request) (int64, error)
}

// Minimal HTTP abstractions so application/domain tests need not import net/http.
type ResponseWriter interface {
	Header() Header
	Write([]byte) (int, error)
	WriteHeader(statusCode int)
}

type Header interface {
	Set(key, value string)
	Get(key string) string
}

type Request interface {
	Cookie(name string) (value string, err error)
	HeaderGet(key string) string
}

// --- outbound persistence ---

type UserRepository interface {
	CreateUser(ctx context.Context, username, email, displayName, passwordHash string) (domainauth.User, error)
	GetUserByID(ctx context.Context, id int64) (domainauth.User, error)
	GetUserByLogin(ctx context.Context, login string) (domainauth.User, error)
	UpdateUser(ctx context.Context, id int64, displayName, email string) (domainauth.User, error)
	CreatePAT(ctx context.Context, userID int64, name, tokenHash, tokenPrefix string, scopes []string, expiresAt *time.Time) (domainauth.PAT, error)
	ListPATs(ctx context.Context, userID int64) ([]domainauth.PAT, error)
	GetPAT(ctx context.Context, userID, id int64) (domainauth.PAT, error)
	DeletePAT(ctx context.Context, userID, id int64) error
	FindUserByPAT(ctx context.Context, tokenHash string) (domainauth.User, domainauth.PAT, error)
}

type ProjectRepository interface {
	ListForUser(ctx context.Context, userID int64) ([]domainprojects.Project, error)
	Create(ctx context.Context, userID int64, key, name, description string) (domainprojects.Project, error)
	GetByKeyForUser(ctx context.Context, key string, userID int64) (domainprojects.Project, error)
	GetByKey(ctx context.Context, key string) (domainprojects.Project, error)
	Update(ctx context.Context, key string, name, description *string) (domainprojects.Project, error)
	ListMembers(ctx context.Context, projectID int64) ([]domainprojects.Member, error)
	AddMember(ctx context.Context, projectID, userID int64, role domainprojects.Role) error
	UpdateMemberRole(ctx context.Context, projectID, userID int64, role domainprojects.Role) error
	RemoveMember(ctx context.Context, projectID, userID int64) error
	RoleOf(ctx context.Context, projectID, userID int64) (domainprojects.Role, error)
	FindUserIDByUsername(ctx context.Context, username string) (int64, error)
}

type BoardRepository interface {
	ListWorkItems(ctx context.Context, projectID int64, f BoardListFilter) ([]domainboards.WorkItem, error)
	CreateWorkItem(ctx context.Context, projectID, createdBy int64, typ domainboards.WorkItemType, title, description string, state domainboards.WorkItemState, assigneeID, iterationID, versionID *int64, priority int) (domainboards.WorkItem, error)
	GetWorkItem(ctx context.Context, projectID, id int64) (domainboards.WorkItem, error)
	PatchWorkItem(ctx context.Context, projectID, id int64, patch BoardPatch) (domainboards.WorkItem, error)
	ListLinks(ctx context.Context, workItemID int64) ([]WorkItemLink, error)
	SyncHashLinks(ctx context.Context, workItemID int64, ids []int64) error
	ListIterations(ctx context.Context, projectID int64) ([]Iteration, error)
	CreateIteration(ctx context.Context, projectID int64, name string) (Iteration, error)
	ListVersions(ctx context.Context, projectID int64) ([]Version, error)
	CreateVersion(ctx context.Context, projectID int64, name string) (Version, error)
}

type BoardListFilter struct {
	Type         string
	State        string
	IterationID  *int64
	NoIteration  bool
	VersionID    *int64
	NoVersion    bool
	AssigneeID   *int64
	Unassigned   bool
}

type BoardPatch struct {
	Title         *string
	Description   *string
	State         *string
	AssigneeID    *int64
	ClearAssignee bool
	IterationID   *int64
	ClearIteration bool
	VersionID     *int64
	ClearVersion  bool
	Priority      *int
}

type WorkItemLink struct {
	ID           int64
	WorkItemID   int64
	LinkType     string
	TargetID     string
	TargetWorkItemID *int64
}

type Iteration struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Version struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Pipeline / agent ports kept focused for use-case tests.

type PipelineYAMLParser interface {
	Parse(raw []byte) (doc any, flat []FlatStep, err error)
}

type FlatStep struct {
	Index   int
	Name    string
	Kind    string
	Script  string
	Publish []PublishSpec
}

type PublishSpec struct {
	Path string
	Name string
}

type PipelineRepository interface {
	ListPipelines(ctx context.Context, projectID int64) ([]Pipeline, error)
	GetPipeline(ctx context.Context, projectID, id int64) (Pipeline, error)
	CreatePipeline(ctx context.Context, projectID, repoID int64, name, yamlPath, defaultBranch string) (Pipeline, error)
	CreateManualRun(ctx context.Context, projectID, pipelineID int64, branch string) (Run, error)
	ListRuns(ctx context.Context, projectID int64, recent bool) ([]Run, error)
	GetRun(ctx context.Context, projectID, runID int64) (Run, error)
	ListArtifacts(ctx context.Context, runID int64) ([]Artifact, error)
	GetArtifact(ctx context.Context, projectID, artifactID int64) (art Artifact, absPath string, err error)
	ReadStepLog(ctx context.Context, runID int64, stepIndex int) (string, error)
	ClaimQueuedRun(ctx context.Context, agentID int64, agentLabels []string) (runID int64, ok bool, err error)
	AppendStepLog(ctx context.Context, runID int64, stepIndex int, chunk string) error
	CompleteStep(ctx context.Context, runID int64, stepIndex int, exitCode int) error
	CompleteRun(ctx context.Context, runID int64, status string) error
	SaveArtifact(ctx context.Context, runID int64, name string, data []byte, contentType string) (Artifact, error)
	LoadJob(ctx context.Context, runID int64) (Job, error)
}

type Pipeline struct {
	ID            int64
	ProjectID     int64
	RepoID        int64
	RepoName      string
	Name          string
	YAMLPath      string
	DefaultBranch string
	YAMLPreview   string
}

type Run struct {
	ID           int64
	PipelineID   int64
	PipelineName string
	Status       string
	Trigger      string
	CommitSHA    string
	Branch       string
	AgentID      *int64
	StartedAt    *time.Time
	FinishedAt   *time.Time
	CreatedAt    time.Time
	Steps        []Step
}

type Step struct {
	ID        int64
	RunID     int64
	StepIndex int
	Name      string
	Status    string
	LogPath   string
	ExitCode  *int
}

type Artifact struct {
	ID          int64
	RunID       int64
	Name        string
	ObjectKey   string
	SizeBytes   int64
	ContentType string
	CreatedAt   time.Time
	DownloadURL string
}

type Job struct {
	JobID      int64
	CommitSHA  string
	Branch     string
	CloneURL   string
	ProjectKey string
	RepoName   string
	Env        map[string]string
	Labels     []string
	Steps      []FlatStep
}

type AgentRepository interface {
	EnsureDefaultPool(ctx context.Context) (Pool, error)
	CreateRegistrationToken(ctx context.Context, poolID int64, ttl time.Duration) (CreatedRegistrationToken, error)
	ListAgents(ctx context.Context) ([]Agent, error)
	Register(ctx context.Context, regToken, name string, labels []string) (agent Agent, token string, err error)
	GetAgent(ctx context.Context, id int64) (Agent, error)
	FindByTokenHash(ctx context.Context, hash string) (Agent, error)
	Heartbeat(ctx context.Context, agentID int64, status string) error
}

type Pool struct {
	ID   int64
	Name string
}

type Agent struct {
	ID              int64
	PoolID          int64
	Name            string
	Labels          []string
	Status          string
	LastHeartbeatAt *time.Time
	CreatedAt       time.Time
}

type RegistrationToken struct {
	ID          int64
	PoolID      int64
	TokenPrefix string
	ExpiresAt   *time.Time
	UsedAt      *time.Time
	CreatedAt   time.Time
}

type CreatedRegistrationToken struct {
	RegistrationToken
	Token string
}
