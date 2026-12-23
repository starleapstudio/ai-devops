package store

import (
	"context"
	"fmt"
)

// SyncCommitWorkItemLinks writes commit → work item links from #ids in a commit message.
// Does not change work-item state.
func (s *Store) SyncCommitWorkItemLinks(ctx context.Context, projectID, repoID int64, sha string, workItemIDs []int64) error {
	sha = fmt.Sprintf("%s", sha)
	if sha == "" {
		return nil
	}
	if _, err := s.db.ExecContext(ctx, `
DELETE FROM work_item_links
WHERE link_type = 'commit' AND target_id = ? AND repo_id = ?`, sha, repoID); err != nil {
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
VALUES (?, 'commit', ?, ?)
ON DUPLICATE KEY UPDATE repo_id = VALUES(repo_id)`, wiID, sha, repoID)
	}
	return nil
}
