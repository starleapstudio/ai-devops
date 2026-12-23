package store

import (
	domainboards "github.com/starleapstudio/ai-devops/internal/api/boards/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

type ListFilter struct {
	Type        string
	State       string
	IterationID *int64
	VersionID   *int64
	AssigneeID  *int64
	Unassigned  bool
	NoIteration bool
	NoVersion   bool
}

func (s *Store) listWorkItems(ctx context.Context, projectID int64, f ListFilter) ([]WorkItem, error) {
	q := `
SELECT w.id, w.project_id, w.type, w.title, COALESCE(w.description,''), w.state,
       w.assignee_id, COALESCE(a.display_name,''), w.iteration_id, COALESCE(i.name,''),
       w.version_id, COALESCE(v.name,''), w.priority, w.created_by, w.created_at, w.updated_at
FROM work_items w
LEFT JOIN users a ON a.id = w.assignee_id
LEFT JOIN iterations i ON i.id = w.iteration_id
LEFT JOIN versions v ON v.id = w.version_id
WHERE w.project_id = ?`
	args := []any{projectID}
	if f.Type != "" {
		q += ` AND w.type = ?`
		args = append(args, f.Type)
	}
	if f.State != "" {
		q += ` AND w.state = ?`
		args = append(args, f.State)
	}
	if f.NoIteration {
		q += ` AND w.iteration_id IS NULL`
	} else if f.IterationID != nil {
		q += ` AND w.iteration_id = ?`
		args = append(args, *f.IterationID)
	}
	if f.NoVersion {
		q += ` AND w.version_id IS NULL`
	} else if f.VersionID != nil {
		q += ` AND w.version_id = ?`
		args = append(args, *f.VersionID)
	}
	if f.Unassigned {
		q += ` AND w.assignee_id IS NULL`
	} else if f.AssigneeID != nil {
		q += ` AND w.assignee_id = ?`
		args = append(args, *f.AssigneeID)
	}
	q += ` ORDER BY w.id DESC LIMIT 500`

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []WorkItem
	for rows.Next() {
		wi, err := scanWorkItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, wi)
	}
	if out == nil {
		out = []WorkItem{}
	}
	return out, rows.Err()
}

func (s *Store) getWorkItem(ctx context.Context, projectID, id int64) (WorkItem, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT w.id, w.project_id, w.type, w.title, COALESCE(w.description,''), w.state,
       w.assignee_id, COALESCE(a.display_name,''), w.iteration_id, COALESCE(i.name,''),
       w.version_id, COALESCE(v.name,''), w.priority, w.created_by, w.created_at, w.updated_at
FROM work_items w
LEFT JOIN users a ON a.id = w.assignee_id
LEFT JOIN iterations i ON i.id = w.iteration_id
LEFT JOIN versions v ON v.id = w.version_id
WHERE w.project_id = ? AND w.id = ?`, projectID, id)
	wi, err := scanWorkItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return WorkItem{}, domain.ErrNotFound
	}
	return wi, err
}

func (s *Store) createWorkItem(ctx context.Context, projectID, createdBy int64, typ WorkItemType, title, description string, state WorkItemState, assigneeID, iterationID, versionID *int64, priority int) (WorkItem, error) {
	title = strings.TrimSpace(title)
	if title == "" || !ValidType(string(typ)) {
		return WorkItem{}, domain.ErrInvalidInput
	}
	if state == "" {
		state = StateNew
	}
	if !ValidState(string(state)) {
		return WorkItem{}, domain.ErrInvalidInput
	}
	if priority <= 0 {
		priority = 2
	}
	res, err := s.db.ExecContext(ctx, `
INSERT INTO work_items (project_id, type, title, description, state, assignee_id, iteration_id, version_id, priority, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		projectID, typ, title, nullIfEmpty(description), state, assigneeID, iterationID, versionID, priority, createdBy)
	if err != nil {
		return WorkItem{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return WorkItem{}, err
	}
	wi, err := s.getWorkItem(ctx, projectID, id)
	if err != nil {
		return WorkItem{}, err
	}
	_ = s.SyncWorkItemRefs(ctx, projectID, wi.ID, wi.Description)
	return s.getWorkItem(ctx, projectID, id)
}

func (s *Store) updateWorkItem(ctx context.Context, projectID, id int64, p PatchWorkItem) (WorkItem, error) {
	cur, err := s.getWorkItem(ctx, projectID, id)
	if err != nil {
		return WorkItem{}, err
	}
	typ := cur.Type
	title := cur.Title
	desc := cur.Description
	state := cur.State
	assignee := cur.AssigneeID
	iteration := cur.IterationID
	version := cur.VersionID
	priority := cur.Priority

	if p.Type != nil {
		if !ValidType(*p.Type) {
			return WorkItem{}, domain.ErrInvalidInput
		}
		typ = WorkItemType(*p.Type)
	}
	if p.Title != nil {
		title = strings.TrimSpace(*p.Title)
		if title == "" {
			return WorkItem{}, domain.ErrInvalidInput
		}
	}
	if p.Description != nil {
		desc = *p.Description
	}
	if p.State != nil {
		if !ValidState(*p.State) {
			return WorkItem{}, domain.ErrInvalidInput
		}
		state = WorkItemState(*p.State)
	}
	if p.AssigneeID != nil {
		assignee = *p.AssigneeID
	}
	if p.IterationID != nil {
		iteration = *p.IterationID
	}
	if p.VersionID != nil {
		version = *p.VersionID
	}
	if p.Priority != nil {
		priority = *p.Priority
	}

	_, err = s.db.ExecContext(ctx, `
UPDATE work_items SET type=?, title=?, description=?, state=?, assignee_id=?, iteration_id=?, version_id=?, priority=?
WHERE project_id=? AND id=?`,
		typ, title, nullIfEmpty(desc), state, assignee, iteration, version, priority, projectID, id)
	if err != nil {
		return WorkItem{}, err
	}
	if p.Description != nil {
		_ = s.SyncWorkItemRefs(ctx, projectID, id, desc)
	}
	return s.getWorkItem(ctx, projectID, id)
}

func (s *Store) SyncWorkItemRefs(ctx context.Context, projectID, workItemID int64, text string) error {
	ids := domainboards.ParseHashIDs(text)
	// Remove previous work_item links for this item
	if _, err := s.db.ExecContext(ctx, `
DELETE FROM work_item_links WHERE work_item_id = ? AND link_type = 'work_item'`, workItemID); err != nil {
		return err
	}
	for _, refID := range ids {
		if refID == workItemID {
			continue
		}
		var exists int
		err := s.db.QueryRowContext(ctx, `
SELECT COUNT(1) FROM work_items WHERE project_id = ? AND id = ?`, projectID, refID).Scan(&exists)
		if err != nil || exists == 0 {
			continue
		}
		_, _ = s.db.ExecContext(ctx, `
INSERT INTO work_item_links (work_item_id, link_type, target_id)
VALUES (?, 'work_item', ?)
ON DUPLICATE KEY UPDATE target_id = VALUES(target_id)`, workItemID, fmt.Sprintf("%d", refID))
	}
	return nil
}

// SyncHashLinks implements the port: re-syncs #123 work-item links from text.
func (s *Store) SyncHashLinks(ctx context.Context, workItemID int64, ids []int64) error {
	var projectID int64
	err := s.db.QueryRowContext(ctx, `SELECT project_id FROM work_items WHERE id = ?`, workItemID).Scan(&projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	return s.SyncWorkItemRefs(ctx, projectID, workItemID, hashIDsToText(ids))
}

func hashIDsToText(ids []int64) string {
	out := ""
	for _, id := range ids {
		if out != "" {
			out += " "
		}
		out += "#" + fmtInt(id)
	}
	return out
}

func fmtInt(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func (s *Store) listLinks(ctx context.Context, workItemID int64) ([]WorkItemLink, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT l.id, l.work_item_id, l.link_type, l.target_id, l.repo_id, l.created_at,
       COALESCE(w.title,''), COALESCE(r.name,'')
FROM work_item_links l
LEFT JOIN work_items w ON l.link_type = 'work_item' AND w.id = CAST(l.target_id AS UNSIGNED)
LEFT JOIN repositories r ON r.id = l.repo_id
WHERE l.work_item_id = ?
ORDER BY l.id`, workItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []WorkItemLink
	for rows.Next() {
		var l WorkItemLink
		var repoID sql.NullInt64
		if err := rows.Scan(&l.ID, &l.WorkItemID, &l.LinkType, &l.TargetID, &repoID, &l.CreatedAt, &l.Title, &l.RepoName); err != nil {
			return nil, err
		}
		if repoID.Valid {
			v := repoID.Int64
			l.RepoID = &v
		}
		out = append(out, l)
	}
	if out == nil {
		out = []WorkItemLink{}
	}
	return out, rows.Err()
}

func (s *Store) ParseRefs(ctx context.Context, projectID int64, text string) ([]ParsedRef, error) {
	ids := domainboards.ParseHashIDs(text)
	var out []ParsedRef
	for _, id := range ids {
		wi, err := s.getWorkItem(ctx, projectID, id)
		if err != nil {
			continue
		}
		out = append(out, ParsedRef{
			ID:    wi.ID,
			Title: wi.Title,
			Type:  string(wi.Type),
			State: string(wi.State),
		})
	}
	if out == nil {
		out = []ParsedRef{}
	}
	return out, nil
}

func (s *Store) listIterations(ctx context.Context, projectID int64) ([]Iteration, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, project_id, name, start_date, end_date FROM iterations
WHERE project_id = ? ORDER BY id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Iteration
	for rows.Next() {
		var it Iteration
		var start, end sql.NullTime
		if err := rows.Scan(&it.ID, &it.ProjectID, &it.Name, &start, &end); err != nil {
			return nil, err
		}
		if start.Valid {
			v := start.Time.Format("2006-01-02")
			it.StartDate = &v
		}
		if end.Valid {
			v := end.Time.Format("2006-01-02")
			it.EndDate = &v
		}
		out = append(out, it)
	}
	if out == nil {
		out = []Iteration{}
	}
	return out, rows.Err()
}

func (s *Store) createIteration(ctx context.Context, projectID int64, name string, start, end *string) (Iteration, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Iteration{}, domain.ErrInvalidInput
	}
	var startVal, endVal any
	if start != nil && *start != "" {
		t, err := time.Parse("2006-01-02", *start)
		if err != nil {
			return Iteration{}, domain.ErrInvalidInput
		}
		startVal = t
	}
	if end != nil && *end != "" {
		t, err := time.Parse("2006-01-02", *end)
		if err != nil {
			return Iteration{}, domain.ErrInvalidInput
		}
		endVal = t
	}
	res, err := s.db.ExecContext(ctx, `
INSERT INTO iterations (project_id, name, start_date, end_date) VALUES (?, ?, ?, ?)`,
		projectID, name, startVal, endVal)
	if err != nil {
		return Iteration{}, err
	}
	id, _ := res.LastInsertId()
	list, err := s.listIterations(ctx, projectID)
	if err != nil {
		return Iteration{}, err
	}
	for _, it := range list {
		if it.ID == id {
			return it, nil
		}
	}
	return Iteration{ID: id, ProjectID: projectID, Name: name}, nil
}

func (s *Store) updateIteration(ctx context.Context, projectID, id int64, name *string, start, end *string) (Iteration, error) {
	curList, err := s.listIterations(ctx, projectID)
	if err != nil {
		return Iteration{}, err
	}
	var cur *Iteration
	for i := range curList {
		if curList[i].ID == id {
			cur = &curList[i]
			break
		}
	}
	if cur == nil {
		return Iteration{}, domain.ErrNotFound
	}
	newName := cur.Name
	if name != nil {
		newName = strings.TrimSpace(*name)
		if newName == "" {
			return Iteration{}, domain.ErrInvalidInput
		}
	}
	startVal, endVal := any(nil), any(nil)
	if cur.StartDate != nil {
		if t, err := time.Parse("2006-01-02", *cur.StartDate); err == nil {
			startVal = t
		}
	}
	if cur.EndDate != nil {
		if t, err := time.Parse("2006-01-02", *cur.EndDate); err == nil {
			endVal = t
		}
	}
	if start != nil {
		if *start == "" {
			startVal = nil
		} else {
			t, err := time.Parse("2006-01-02", *start)
			if err != nil {
				return Iteration{}, domain.ErrInvalidInput
			}
			startVal = t
		}
	}
	if end != nil {
		if *end == "" {
			endVal = nil
		} else {
			t, err := time.Parse("2006-01-02", *end)
			if err != nil {
				return Iteration{}, domain.ErrInvalidInput
			}
			endVal = t
		}
	}
	if _, err := s.db.ExecContext(ctx, `
UPDATE iterations SET name=?, start_date=?, end_date=? WHERE project_id=? AND id=?`,
		newName, startVal, endVal, projectID, id); err != nil {
		return Iteration{}, err
	}
	list, err := s.listIterations(ctx, projectID)
	if err != nil {
		return Iteration{}, err
	}
	for _, it := range list {
		if it.ID == id {
			return it, nil
		}
	}
	return Iteration{}, domain.ErrNotFound
}

func (s *Store) updateVersion(ctx context.Context, projectID, id int64, name string) (Version, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Version{}, domain.ErrInvalidInput
	}
	res, err := s.db.ExecContext(ctx, `UPDATE versions SET name=? WHERE project_id=? AND id=?`, name, projectID, id)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") || strings.Contains(err.Error(), "1062") {
			return Version{}, domain.ErrConflict
		}
		return Version{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Version{}, domain.ErrNotFound
	}
	return Version{ID: id, ProjectID: projectID, Name: name}, nil
}

func (s *Store) listVersions(ctx context.Context, projectID int64) ([]Version, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, project_id, name FROM versions WHERE project_id = ? ORDER BY id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Version
	for rows.Next() {
		var v Version
		if err := rows.Scan(&v.ID, &v.ProjectID, &v.Name); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if out == nil {
		out = []Version{}
	}
	return out, rows.Err()
}

func (s *Store) createVersion(ctx context.Context, projectID int64, name string) (Version, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Version{}, domain.ErrInvalidInput
	}
	res, err := s.db.ExecContext(ctx, `
INSERT INTO versions (project_id, name) VALUES (?, ?)`, projectID, name)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") || strings.Contains(err.Error(), "1062") {
			return Version{}, domain.ErrConflict
		}
		return Version{}, err
	}
	id, _ := res.LastInsertId()
	return Version{ID: id, ProjectID: projectID, Name: name}, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanWorkItem(row rowScanner) (WorkItem, error) {
	var (
		wi                                 WorkItem
		assigneeID, iterationID, versionID sql.NullInt64
		assigneeName, iterName, verName    string
		typ, state                         string
	)
	err := row.Scan(
		&wi.ID, &wi.ProjectID, &typ, &wi.Title, &wi.Description, &state,
		&assigneeID, &assigneeName, &iterationID, &iterName,
		&versionID, &verName, &wi.Priority, &wi.CreatedBy, &wi.CreatedAt, &wi.UpdatedAt,
	)
	if err != nil {
		return WorkItem{}, err
	}
	wi.Type = WorkItemType(typ)
	wi.State = WorkItemState(state)
	if assigneeID.Valid {
		v := assigneeID.Int64
		wi.AssigneeID = &v
		wi.AssigneeName = assigneeName
	}
	if iterationID.Valid {
		v := iterationID.Int64
		wi.IterationID = &v
		wi.IterationName = iterName
	}
	if versionID.Valid {
		v := versionID.Int64
		wi.VersionID = &v
		wi.VersionName = verName
	}
	return wi, nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
