package repos

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

type createPullReq struct {
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	SourceBranch string  `json:"sourceBranch"`
	TargetBranch string  `json:"targetBranch"`
	AssigneeIDs  []int64 `json:"assigneeIds"`
}

type patchPullReq struct {
	Title       *string  `json:"title"`
	Description *string  `json:"description"`
	AssigneeIDs *[]int64 `json:"assigneeIds"`
	Abandon     *bool    `json:"abandon"`
}

type reviewReq struct {
	State string `json:"state"`
	Body  string `json:"body"`
}

type pullView struct {
	ID             int64     `json:"id"`
	RepoID         int64     `json:"repoId"`
	Number         int       `json:"number"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	SourceBranch   string    `json:"sourceBranch"`
	TargetBranch   string    `json:"targetBranch"`
	AuthorID       int64     `json:"authorId"`
	AuthorName     string    `json:"authorName"`
	Status         string    `json:"status"`
	MergeCommitSHA string    `json:"mergeCommitSha,omitempty"`
	AssigneeIDs    []int64   `json:"assigneeIds"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
	CheckStatus    string    `json:"checkStatus,omitempty"`
}

type reviewView struct {
	ID           int64     `json:"id"`
	PRID         int64     `json:"prId"`
	ReviewerID   int64     `json:"reviewerId"`
	ReviewerName string    `json:"reviewerName"`
	State        string    `json:"state"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"createdAt"`
}

type linkView struct {
	WorkItemID int64  `json:"workItemId"`
	Title      string `json:"title"`
	Type       string `json:"type"`
	State      string `json:"state"`
}

func toPullView(p interfaces.PullRequest) pullView {
	ids := p.AssigneeIDs
	if ids == nil {
		ids = []int64{}
	}
	return pullView{
		ID: p.ID, RepoID: p.RepoID, Number: p.Number, Title: p.Title, Description: p.Description,
		SourceBranch: p.SourceBranch, TargetBranch: p.TargetBranch, AuthorID: p.AuthorID, AuthorName: p.AuthorName,
		Status: p.Status, MergeCommitSHA: p.MergeCommitSHA, AssigneeIDs: ids, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func toPullViews(items []interfaces.PullRequest) []pullView {
	out := make([]pullView, 0, len(items))
	for _, p := range items {
		out = append(out, toPullView(p))
	}
	return out
}

func toReviewView(r interfaces.PullRequestReview) reviewView {
	return reviewView{
		ID: r.ID, PRID: r.PRID, ReviewerID: r.ReviewerID, ReviewerName: r.ReviewerName,
		State: r.State, Body: r.Body, CreatedAt: r.CreatedAt,
	}
}

func (h *Handlers) repoName(r *http.Request) string { return chi.URLParam(r, "repo") }

func (h *Handlers) prNumber(r *http.Request) (int, error) {
	return strconv.Atoi(chi.URLParam(r, "number"))
}

func (h *Handlers) ListPulls(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	filter := r.URL.Query().Get("filter")
	items, err := h.Svc.ListPulls(r.Context(), h.key(r), uid, h.repoName(r), filter)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	views := toPullViews(items)
	for i, p := range items {
		views[i].CheckStatus = h.Svc.PullCheckSummary(r.Context(), h.key(r), uid, h.repoName(r), p.Number)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": views, "filter": filter})
}

func (h *Handlers) CreatePull(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	var req createPullReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	pr, err := h.Svc.CreatePull(r.Context(), h.key(r), uid, h.repoName(r), req.Title, req.Description, req.SourceBranch, req.TargetBranch, req.AssigneeIDs)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toPullView(pr))
}

func (h *Handlers) GetPull(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	n, err := h.prNumber(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput)
		return
	}
	pr, err := h.Svc.GetPull(r.Context(), h.key(r), uid, h.repoName(r), n)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toPullView(pr))
}

func (h *Handlers) PatchPull(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	n, err := h.prNumber(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput)
		return
	}
	var req patchPullReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if req.Abandon != nil && *req.Abandon {
		pr, err := h.Svc.AbandonPull(r.Context(), h.key(r), uid, h.repoName(r), n)
		if err != nil {
			httpx.WriteErr(w, err)
			return
		}
		httpx.JSON(w, http.StatusOK, toPullView(pr))
		return
	}
	pr, err := h.Svc.UpdatePull(r.Context(), h.key(r), uid, h.repoName(r), n, req.Title, req.Description, req.AssigneeIDs)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toPullView(pr))
}

func (h *Handlers) AbandonPull(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	n, err := h.prNumber(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput)
		return
	}
	pr, err := h.Svc.AbandonPull(r.Context(), h.key(r), uid, h.repoName(r), n)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toPullView(pr))
}

func (h *Handlers) MergePull(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	n, err := h.prNumber(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput)
		return
	}
	pr, err := h.Svc.MergePull(r.Context(), h.key(r), uid, h.repoName(r), n)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toPullView(pr))
}

func (h *Handlers) AddReview(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	n, err := h.prNumber(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput)
		return
	}
	var req reviewReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	rev, err := h.Svc.AddReview(r.Context(), h.key(r), uid, h.repoName(r), n, req.State, req.Body)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toReviewView(rev))
}

func (h *Handlers) ListReviews(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	n, err := h.prNumber(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput)
		return
	}
	items, err := h.Svc.ListReviews(r.Context(), h.key(r), uid, h.repoName(r), n)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	out := make([]reviewView, 0, len(items))
	for _, item := range items {
		out = append(out, toReviewView(item))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handlers) PullDiff(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	n, err := h.prNumber(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput)
		return
	}
	diff, err := h.Svc.PullDiff(r.Context(), h.key(r), uid, h.repoName(r), n)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"diff": diff})
}

func (h *Handlers) PullChecks(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	n, err := h.prNumber(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput)
		return
	}
	runs, sha, err := h.Svc.PullChecks(r.Context(), h.key(r), uid, h.repoName(r), n)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	items := make([]map[string]any, 0, len(runs))
	for _, run := range runs {
		items = append(items, map[string]any{
			"runId":        run.ID,
			"pipelineId":   run.PipelineID,
			"pipelineName": run.PipelineName,
			"status":       run.Status,
			"trigger":      run.Trigger,
			"commitSha":    run.CommitSHA,
			"branch":       run.Branch,
			"createdAt":    run.CreatedAt,
		})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"commitSha": sha, "items": items})
}

func (h *Handlers) PullLinks(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	n, err := h.prNumber(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput)
		return
	}
	items, err := h.Svc.ListPullLinks(r.Context(), h.key(r), uid, h.repoName(r), n)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	out := make([]linkView, 0, len(items))
	for _, l := range items {
		out = append(out, linkView{WorkItemID: l.WorkItemID, Title: l.Title, Type: l.Type, State: l.State})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

// RegisterPullRoutes mounts PR endpoints under an already-authenticated group.
func (h *Handlers) RegisterPullRoutes(pr chi.Router) {
	pr.Get("/projects/{key}/repos/{repo}/pulls", h.ListPulls)
	pr.Post("/projects/{key}/repos/{repo}/pulls", h.CreatePull)
	pr.Get("/projects/{key}/repos/{repo}/pulls/{number}", h.GetPull)
	pr.Patch("/projects/{key}/repos/{repo}/pulls/{number}", h.PatchPull)
	pr.Post("/projects/{key}/repos/{repo}/pulls/{number}/abandon", h.AbandonPull)
	pr.Post("/projects/{key}/repos/{repo}/pulls/{number}/merge", h.MergePull)
	pr.Post("/projects/{key}/repos/{repo}/pulls/{number}/reviews", h.AddReview)
	pr.Get("/projects/{key}/repos/{repo}/pulls/{number}/reviews", h.ListReviews)
	pr.Get("/projects/{key}/repos/{repo}/pulls/{number}/diff", h.PullDiff)
	pr.Get("/projects/{key}/repos/{repo}/pulls/{number}/checks", h.PullChecks)
	pr.Get("/projects/{key}/repos/{repo}/pulls/{number}/links", h.PullLinks)
}
