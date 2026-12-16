package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

func (s *Store) ListPRs(ctx context.Context, repoID int64, filter string, userID int64) ([]interfaces.PullRequest, error) {
	q := `
SELECT p.id, p.repo_id, p.number, p.title, COALESCE(p.description,''), p.source_branch, p.target_branch,
       p.author_id, COALESCE(u.display_name, u.username, ''), p.status, COALESCE(p.merge_commit_sha,''),
       p.created_at, p.updated_at
FROM pull_requests p
JOIN users u ON u.id = p.author_id
WHERE p.repo_id = ?`
	args := []any{repoID}
	switch filter {
	case "mine_created":
		q += ` AND p.author_id = ?`
		args = append(args, userID)
	case "mine_assigned":
		q += ` AND EXISTS (SELECT 1 FROM pull_request_assignees a WHERE a.pr_id = p.id AND a.user_id = ?)`
		args = append(args, userID)
	case "active", "completed", "abandoned":
		q += ` AND p.status = ?`
		args = append(args, filter)
	default:
		return nil, domain.ErrInvalidInput
	}
	q += ` ORDER BY p.updated_at DESC, p.number DESC LIMIT 500`

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []interfaces.PullRequest
	for rows.Next() {
		pr, err := scanPR(rows)
		if err != nil {
			return nil, err
		}
		ids, err := s.listAssigneeIDs(ctx, pr.ID)
		if err != nil {
			return nil, err
		}
		pr.AssigneeIDs = ids
		out = append(out, pr)
	}
	if out == nil {
		out = []interfaces.PullRequest{}
	}
	return out, rows.Err()
}

func (s *Store) GetPR(ctx context.Context, repoID int64, number int) (interfaces.PullRequest, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT p.id, p.repo_id, p.number, p.title, COALESCE(p.description,''), p.source_branch, p.target_branch,
       p.author_id, COALESCE(u.display_name, u.username, ''), p.status, COALESCE(p.merge_commit_sha,''),
       p.created_at, p.updated_at
FROM pull_requests p
JOIN users u ON u.id = p.author_id
WHERE p.repo_id = ? AND p.number = ?`, repoID, number)
	pr, err := scanPR(row)
	if errors.Is(err, sql.ErrNoRows) {
		return interfaces.PullRequest{}, domain.ErrNotFound
	}
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	ids, err := s.listAssigneeIDs(ctx, pr.ID)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	pr.AssigneeIDs = ids
	return pr, nil
}

func (s *Store) CreatePR(ctx context.Context, repoID, authorID int64, title, description, source, target string, assigneeIDs []int64) (interfaces.PullRequest, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var next int
	err = tx.QueryRowContext(ctx, `
SELECT COALESCE(MAX(number), 0) + 1 FROM pull_requests WHERE repo_id = ?`, repoID).Scan(&next)
	if err != nil {
		return interfaces.PullRequest{}, err
	}

	res, err := tx.ExecContext(ctx, `
INSERT INTO pull_requests (repo_id, number, title, description, source_branch, target_branch, author_id, status)
VALUES (?, ?, ?, ?, ?, ?, ?, 'active')`,
		repoID, next, title, description, source, target, authorID)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") || strings.Contains(err.Error(), "1062") {
			return interfaces.PullRequest{}, domain.ErrConflict
		}
		return interfaces.PullRequest{}, err
	}
	prID, err := res.LastInsertId()
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	if err := replaceAssigneesTx(ctx, tx, prID, assigneeIDs); err != nil {
		return interfaces.PullRequest{}, err
	}
	if err := tx.Commit(); err != nil {
		return interfaces.PullRequest{}, err
	}
	return s.GetPR(ctx, repoID, next)
}

func (s *Store) UpdatePR(ctx context.Context, repoID int64, number int, title, description *string, assigneeIDs *[]int64) (interfaces.PullRequest, error) {
	pr, err := s.GetPR(ctx, repoID, number)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	if pr.Status != "active" {
		return interfaces.PullRequest{}, domain.ErrConflict
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	defer func() { _ = tx.Rollback() }()

	sets := []string{}
	args := []any{}
	if title != nil {
		sets = append(sets, "title = ?")
		args = append(args, strings.TrimSpace(*title))
	}
	if description != nil {
		sets = append(sets, "description = ?")
		args = append(args, *description)
	}
	if len(sets) > 0 {
		args = append(args, pr.ID)
		_, err = tx.ExecContext(ctx, `UPDATE pull_requests SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
		if err != nil {
			return interfaces.PullRequest{}, err
		}
	}
	if assigneeIDs != nil {
		if err := replaceAssigneesTx(ctx, tx, pr.ID, *assigneeIDs); err != nil {
			return interfaces.PullRequest{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return interfaces.PullRequest{}, err
	}
	return s.GetPR(ctx, repoID, number)
}

func (s *Store) AbandonPR(ctx context.Context, repoID int64, number int) (interfaces.PullRequest, error) {
	pr, err := s.GetPR(ctx, repoID, number)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	if pr.Status != "active" {
		return interfaces.PullRequest{}, domain.ErrConflict
	}
	_, err = s.db.ExecContext(ctx, `
UPDATE pull_requests SET status = 'abandoned' WHERE id = ? AND status = 'active'`, pr.ID)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	return s.GetPR(ctx, repoID, number)
}

func (s *Store) CompletePR(ctx context.Context, repoID int64, number int, mergeSHA string) (interfaces.PullRequest, error) {
	pr, err := s.GetPR(ctx, repoID, number)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	if pr.Status != "active" {
		return interfaces.PullRequest{}, domain.ErrConflict
	}
	_, err = s.db.ExecContext(ctx, `
UPDATE pull_requests SET status = 'completed', merge_commit_sha = ?
WHERE id = ? AND status = 'active'`, mergeSHA, pr.ID)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	return s.GetPR(ctx, repoID, number)
}

func (s *Store) AddReview(ctx context.Context, prID, reviewerID int64, state, body string) (interfaces.PullRequestReview, error) {
	res, err := s.db.ExecContext(ctx, `
INSERT INTO pull_request_reviews (pr_id, reviewer_id, state, body)
VALUES (?, ?, ?, ?)`, prID, reviewerID, state, body)
	if err != nil {
		return interfaces.PullRequestReview{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return interfaces.PullRequestReview{}, err
	}
	row := s.db.QueryRowContext(ctx, `
SELECT r.id, r.pr_id, r.reviewer_id, COALESCE(u.display_name, u.username, ''), r.state, COALESCE(r.body,''), r.created_at
FROM pull_request_reviews r
JOIN users u ON u.id = r.reviewer_id
WHERE r.id = ?`, id)
	return scanReview(row)
}

func (s *Store) ListReviews(ctx context.Context, prID int64) ([]interfaces.PullRequestReview, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT r.id, r.pr_id, r.reviewer_id, COALESCE(u.display_name, u.username, ''), r.state, COALESCE(r.body,''), r.created_at
FROM pull_request_reviews r
JOIN users u ON u.id = r.reviewer_id
WHERE r.pr_id = ?
ORDER BY r.id ASC`, prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []interfaces.PullRequestReview
	for rows.Next() {
		rev, err := scanReview(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rev)
	}
	if out == nil {
		out = []interfaces.PullRequestReview{}
	}
	return out, rows.Err()
}

func (s *Store) SyncPRWorkItemLinks(ctx context.Context, projectID, repoID int64, prNumber int, workItemIDs []int64) error {
	target := fmt.Sprintf("%d", prNumber)
	if _, err := s.db.ExecContext(ctx, `
DELETE FROM work_item_links
WHERE link_type = 'pull_request' AND target_id = ? AND repo_id = ?`, target, repoID); err != nil {
		return err
	}
	for _, wiID := range workItemIDs {
		var exists int
		err := s.db.QueryRowContext(ctx, `
SELECT COUNT(1) FROM work_items WHERE project_id = ? AND id = ?`, projectID, wiID).Scan(&exists)
		if err != nil || exists == 0 {
			continue
		}
		_, _ = s.db.ExecContext(ctx, `
INSERT INTO work_item_links (work_item_id, link_type, target_id, repo_id)
VALUES (?, 'pull_request', ?, ?)
ON DUPLICATE KEY UPDATE repo_id = VALUES(repo_id)`, wiID, target, repoID)
	}
	return nil
}

func (s *Store) ListPRWorkItemLinks(ctx context.Context, projectID, repoID int64, prNumber int) ([]interfaces.PRWorkItemLink, error) {
	target := fmt.Sprintf("%d", prNumber)
	rows, err := s.db.QueryContext(ctx, `
SELECT w.id, w.title, w.type, w.state
FROM work_item_links l
JOIN work_items w ON w.id = l.work_item_id
WHERE l.link_type = 'pull_request' AND l.target_id = ? AND l.repo_id = ? AND w.project_id = ?
ORDER BY w.id`, target, repoID, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []interfaces.PRWorkItemLink
	for rows.Next() {
		var l interfaces.PRWorkItemLink
		if err := rows.Scan(&l.WorkItemID, &l.Title, &l.Type, &l.State); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	if out == nil {
		out = []interfaces.PRWorkItemLink{}
	}
	return out, rows.Err()
}

func (s *Store) listAssigneeIDs(ctx context.Context, prID int64) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT user_id FROM pull_request_assignees WHERE pr_id = ? ORDER BY user_id`, prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	if out == nil {
		out = []int64{}
	}
	return out, rows.Err()
}

func replaceAssigneesTx(ctx context.Context, tx *sql.Tx, prID int64, assigneeIDs []int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM pull_request_assignees WHERE pr_id = ?`, prID); err != nil {
		return err
	}
	seen := map[int64]struct{}{}
	for _, uid := range assigneeIDs {
		if uid <= 0 {
			continue
		}
		if _, ok := seen[uid]; ok {
			continue
		}
		seen[uid] = struct{}{}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO pull_request_assignees (pr_id, user_id) VALUES (?, ?)`, prID, uid); err != nil {
			return err
		}
	}
	return nil
}

func scanPR(row rowScanner) (interfaces.PullRequest, error) {
	var pr interfaces.PullRequest
	err := row.Scan(
		&pr.ID, &pr.RepoID, &pr.Number, &pr.Title, &pr.Description, &pr.SourceBranch, &pr.TargetBranch,
		&pr.AuthorID, &pr.AuthorName, &pr.Status, &pr.MergeCommitSHA, &pr.CreatedAt, &pr.UpdatedAt,
	)
	return pr, err
}

func scanReview(row rowScanner) (interfaces.PullRequestReview, error) {
	var r interfaces.PullRequestReview
	err := row.Scan(&r.ID, &r.PRID, &r.ReviewerID, &r.ReviewerName, &r.State, &r.Body, &r.CreatedAt)
	return r, err
}

// Compile-time proof that Store implements PullRequestRepository.
var _ interfaces.PullRequestRepository = (*Store)(nil)
