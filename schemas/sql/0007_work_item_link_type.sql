-- Allow work-item to work-item refs via hash id (UI jump only, never auto-changes state)
ALTER TABLE work_item_links
  MODIFY link_type ENUM('pull_request','commit','pipeline_run','work_item') NOT NULL;
