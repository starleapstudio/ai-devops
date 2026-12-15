-- Pipelines, runs, steps, artifacts
CREATE TABLE pipelines (
  id             BIGINT PRIMARY KEY AUTO_INCREMENT,
  project_id     BIGINT NOT NULL,
  repo_id        BIGINT NOT NULL,
  name           VARCHAR(128) NOT NULL,
  yaml_path      VARCHAR(512) NOT NULL DEFAULT 'pipeline.yml',
  default_branch VARCHAR(255) NOT NULL DEFAULT 'main',
  UNIQUE KEY uk_pipe (project_id, name),
  CONSTRAINT fk_pipe_proj FOREIGN KEY (project_id) REFERENCES projects(id),
  CONSTRAINT fk_pipe_repo FOREIGN KEY (repo_id) REFERENCES repositories(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE pipeline_runs (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  pipeline_id BIGINT NOT NULL,
  status      ENUM('queued','running','succeeded','failed','canceled') NOT NULL DEFAULT 'queued',
  `trigger`   ENUM('manual','push','pr') NOT NULL,
  commit_sha  CHAR(40) NOT NULL,
  branch      VARCHAR(255) NOT NULL,
  agent_id    BIGINT NULL,
  started_at  DATETIME(3) NULL,
  finished_at DATETIME(3) NULL,
  created_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_run_pipe (pipeline_id, created_at),
  KEY idx_run_status (status, created_at),
  CONSTRAINT fk_run_pipe FOREIGN KEY (pipeline_id) REFERENCES pipelines(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE pipeline_steps (
  id           BIGINT PRIMARY KEY AUTO_INCREMENT,
  run_id       BIGINT NOT NULL,
  step_index   INT NOT NULL,
  name         VARCHAR(128) NOT NULL,
  status       ENUM('pending','running','succeeded','failed','skipped') NOT NULL DEFAULT 'pending',
  log_path     VARCHAR(512) NULL,
  exit_code    INT NULL,
  UNIQUE KEY uk_step (run_id, step_index),
  CONSTRAINT fk_step_run FOREIGN KEY (run_id) REFERENCES pipeline_runs(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE artifacts (
  id           BIGINT PRIMARY KEY AUTO_INCREMENT,
  run_id       BIGINT NOT NULL,
  name         VARCHAR(128) NOT NULL,
  object_key   VARCHAR(512) NOT NULL,
  size_bytes   BIGINT NOT NULL DEFAULT 0,
  content_type VARCHAR(128) NOT NULL DEFAULT 'application/octet-stream',
  created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_art_run (run_id),
  CONSTRAINT fk_art_run FOREIGN KEY (run_id) REFERENCES pipeline_runs(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
