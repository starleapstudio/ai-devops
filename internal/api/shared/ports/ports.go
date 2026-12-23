package ports

import (
	"context"
	"time"

	gitrepo "github.com/starleapstudio/ai-devops/internal/api/shared/git"
	domainauth "github.com/starleapstudio/ai-devops/internal/api/auth/domain"
	domainboards "github.com/starleapstudio/ai-devops/internal/api/boards/domain"
	domainpipe "github.com/starleapstudio/ai-devops/internal/api/pipelines/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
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

// SecretCipher encrypts project secret values at rest.
type SecretCipher interface {
	Encrypt(plaintext []byte) ([]byte, error)
	Decrypt(blob []byte) ([]byte, error)
	EncryptString(s string) ([]byte, error)
	DecryptString(blob []byte) (string, error)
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
	ListSSHKeys(ctx context.Context, userID int64) ([]domainauth.SSHKey, error)
	CreateSSHKey(ctx context.Context, userID int64, title, publicKey, fingerprint string) (domainauth.SSHKey, error)
	DeleteSSHKey(ctx context.Context, userID, id int64) error
	FindUserBySSHFingerprint(ctx context.Context, fingerprint string) (domainauth.User, error)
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
	// FindUserIDByUsernameOrEmail supports add-member by login (username or email).
	FindUserIDByUsernameOrEmail(ctx context.Context, login string) (int64, error)
}

// SecretRepository persists encrypted project secrets.
type SecretRepository interface {
	ListSecrets(ctx context.Context, projectID int64) ([]domainprojects.SecretMeta, error)
	UpsertSecret(ctx context.Context, projectID int64, name string, valueEnc []byte) (domainprojects.SecretMeta, error)
	DeleteSecret(ctx context.Context, projectID int64, name string) error
	// ListSecretCiphertexts returns name → ciphertext for decrypt at inject/redact.
	ListSecretCiphertexts(ctx context.Context, projectID int64) (map[string][]byte, error)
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
	UpdateIteration(ctx context.Context, projectID, id int64, name *string, start, end *string) (Iteration, error)
	ListVersions(ctx context.Context, projectID int64) ([]Version, error)
	CreateVersion(ctx context.Context, projectID int64, name string) (Version, error)
	UpdateVersion(ctx context.Context, projectID, id int64, name string) (Version, error)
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
	Type         *string
	Title        *string
	Description  *string
	State        *string
	AssigneeID   *int64
	ClearAssignee bool
	IterationID  *int64
	ClearIteration bool
	VersionID     *int64
	ClearVersion  bool
	Priority      *int
}

type WorkItemLink struct {
	ID               int64
	WorkItemID       int64
	LinkType         string
	TargetID         string
	TargetWorkItemID *int64
	Title            string
	RepoID           *int64
	RepoName         string
}

type Iteration struct {
	ID        int64
	Name      string
	StartDate *string
	EndDate   *string
}

type Version struct {
	ID   int64
	Name string
}

// Pipeline / agent ports kept focused for use-case tests.

type PipelineYAMLParser interface {
	Parse(raw []byte) (doc any, flat []FlatStep, err error)
}

// FlatStep/PublishSpec are re-exports of the pipelines domain types.
type (
	FlatStep   = domainpipe.FlatStep
	PublishSpec = domainpipe.PublishSpec
)

type PipelineRepository interface {
	ListPipelines(ctx context.Context, projectID int64) ([]Pipeline, error)
	ListPipelinesByRepo(ctx context.Context, projectID, repoID int64) ([]Pipeline, error)
	GetPipeline(ctx context.Context, projectID, id int64) (Pipeline, error)
	CreatePipeline(ctx context.Context, projectID, repoID int64, name, yamlPath, defaultBranch string) (Pipeline, error)
	CreateManualRun(ctx context.Context, projectID, pipelineID int64, branch string) (Run, error)
	// CancelRun marks a queued/running run as canceled.
	CancelRun(ctx context.Context, projectID, runID int64) (Run, error)
	// Rerun creates a new queued run with the same pipeline/branch/SHA as an existing run.
	Rerun(ctx context.Context, projectID, runID int64) (Run, error)
	// ExpireArtifacts deletes artifact files and rows older than ttlDays.
	ExpireArtifacts(ctx context.Context, ttlDays int) (int, error)
	// RequeueRunsForStaleAgents requeues running jobs whose agent heartbeat is older than timeoutSec.
	RequeueRunsForStaleAgents(ctx context.Context, timeoutSec int) (int, error)
	// CreateTriggeredRun enqueues a run with an explicit trigger (push|pr|manual) and commit SHA.
	CreateTriggeredRun(ctx context.Context, projectID, pipelineID int64, trigger, branch, commitSHA string) (Run, error)
	// ReadPipelineYAML loads pipeline.yml (or configured path) at branch; empty → default template.
	ReadPipelineYAML(ctx context.Context, projectID, pipelineID int64, branch string) ([]byte, error)
	ListRuns(ctx context.Context, projectID int64, recent bool) ([]Run, error)
	// ListRunsByCommit returns recent runs for a repo whose commit_sha matches (PR checks).
	ListRunsByCommit(ctx context.Context, projectID, repoID int64, commitSHA string) ([]Run, error)
	GetRun(ctx context.Context, projectID, runID int64) (Run, error)
	// GetRunUnscoped fetches a run by ID without project scoping; used by the
	// agent coordinator to verify which agent claimed a run.
	GetRunUnscoped(ctx context.Context, runID int64) (Run, error)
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
	ProjectID    int64 // set on GetRunUnscoped / when known; 0 if unset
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
	MarkOfflineStale(ctx context.Context, timeoutSec int) error
}

// --- repos module ---

// Repository is the repo aggregate exposed to the application layer.
// It carries presentation-free data; CloneURL is computed by the outbound
// adapter which knows the external base URL.
type Repository struct {
	ID            int64
	ProjectID     int64
	ProjectKey    string
	Name          string
	DefaultBranch string
	DiskPath      string
	CloneURL      string
	SSHCloneURL   string
	CreatedAt     time.Time
}

type RepoRepository interface {
	List(ctx context.Context, projectID int64, projectKey string) ([]Repository, error)
	GetByName(ctx context.Context, projectID int64, projectKey, name string) (Repository, error)
	GetByProjectKeyAndName(ctx context.Context, projectKey, name string) (Repository, error)
	Create(ctx context.Context, projectID int64, projectKey, name, defaultBranch string) (Repository, error)
	// AbsPath resolves a repo's on-disk absolute path for git operations.
	AbsPath(diskPath string) string
	// Repo permission overrides (user-level).
	GetRepoPermission(ctx context.Context, repoID, userID int64) (level string, ok bool, err error)
	ListRepoPermissions(ctx context.Context, repoID int64) ([]RepoPermission, error)
	SetRepoPermission(ctx context.Context, repoID, userID int64, level string) error
	DeleteRepoPermission(ctx context.Context, repoID, userID int64) error
	// SyncCommitWorkItemLinks writes commit links from #ids in a commit message; does not change work-item state.
	SyncCommitWorkItemLinks(ctx context.Context, projectID, repoID int64, sha string, workItemIDs []int64) error
}

// RepoPermission is a per-user ACL override on a repository.
type RepoPermission struct {
	RepoID      int64
	UserID      int64
	Username    string
	DisplayName string
	Level       string
}

// --- pull requests ---

type PullRequest struct {
	ID             int64
	RepoID         int64
	Number         int
	Title          string
	Description    string
	SourceBranch   string
	TargetBranch   string
	AuthorID       int64
	AuthorName     string
	Status         string
	MergeCommitSHA string
	AssigneeIDs    []int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type PullRequestReview struct {
	ID         int64
	PRID       int64
	ReviewerID int64
	ReviewerName string
	State      string
	Body       string
	CreatedAt  time.Time
}

type PRWorkItemLink struct {
	WorkItemID int64
	Title      string
	Type       string
	State      string
}

type PullRequestRepository interface {
	ListPRs(ctx context.Context, repoID int64, filter string, userID int64) ([]PullRequest, error)
	GetPR(ctx context.Context, repoID int64, number int) (PullRequest, error)
	CreatePR(ctx context.Context, repoID, authorID int64, title, description, source, target string, assigneeIDs []int64) (PullRequest, error)
	UpdatePR(ctx context.Context, repoID int64, number int, title, description *string, assigneeIDs *[]int64) (PullRequest, error)
	AbandonPR(ctx context.Context, repoID int64, number int) (PullRequest, error)
	CompletePR(ctx context.Context, repoID int64, number int, mergeSHA string) (PullRequest, error)
	AddReview(ctx context.Context, prID, reviewerID int64, state, body string) (PullRequestReview, error)
	ListReviews(ctx context.Context, prID int64) ([]PullRequestReview, error)
	// SyncPRWorkItemLinks writes pull_request links from #ids in description; does not change work-item state.
	SyncPRWorkItemLinks(ctx context.Context, projectID, repoID int64, prNumber int, workItemIDs []int64) error
	ListPRWorkItemLinks(ctx context.Context, projectID, repoID int64, prNumber int) ([]PRWorkItemLink, error)
}

// --- git browsing (outbound) ---

// TreeEntry/BlobResult/CommitInfo/BranchInfo mirror shared/git browse types
// but stay presentation-free (no json tags) per hexagonal DTO rules.
type (
	TreeEntry  = gitrepo.TreeEntry
	BlobResult = gitrepo.BlobResult
	CommitInfo = gitrepo.CommitInfo
	BranchInfo = gitrepo.BranchInfo
)

// GitBrowser is the outbound port for reading repository content.
// The repos outbound adapter implements it by delegating to shared/git.
type GitBrowser interface {
	ListTree(absPath, ref, dirPath string) ([]TreeEntry, error)
	ReadBlob(absPath, ref, filePath string) (BlobResult, error)
	ListCommits(absPath, ref string, limit int) ([]CommitInfo, error)
	ListBranches(absPath string) ([]BranchInfo, error)
	GetCommit(absPath, sha string) (CommitInfo, error)
	CommitDiff(absPath, sha string) (string, error)
	// NotFound reports whether err means "ref/path not found" for 404 mapping.
	NotFound(err error) bool
}

// GitMerger is the outbound port for branch existence checks, diffs, and rebase+FF merge.
type GitMerger interface {
	BranchExists(absPath, branch string) (bool, error)
	TipSHA(absPath, branch string) (string, error)
	UnifiedDiff(absPath, source, target string) (string, error)
	RebaseAndFastForward(absPath, source, target string) (mergeTip string, err error)
	IsRebaseConflict(err error) bool
	IsNotFound(err error) bool
}

// PipelineChecks is a narrow port used by repos PR checks (avoid full pipelines import cycle).
type PipelineChecks interface {
	ChecksForCommit(ctx context.Context, projectKey string, userID, repoID int64, commitSHA string) ([]Run, error)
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
