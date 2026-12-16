-- Add created_at to project_secrets for list/UI timestamps.
ALTER TABLE project_secrets
  ADD COLUMN created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3);
