-- Boards: iterations, versions, work items, work-item links
CREATE TABLE iterations (
  id         BIGINT PRIMARY KEY AUTO_INCREMENT,
  project_id BIGINT NOT NULL,
  name       VARCHAR(128) NOT NULL,
  start_date DATE NULL,
  end_date   DATE NULL,
  KEY idx_iter_proj (project_id),
  CONSTRAINT fk_iter_proj FOREIGN KEY (project_id) REFERENCES projects(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE versions (
  id         BIGINT PRIMARY KEY AUTO_INCREMENT,
  project_id BIGINT NOT NULL,
  name       VARCHAR(64) NOT NULL,
  UNIQUE KEY uk_ver_proj_name (project_id, name),
  CONSTRAINT fk_ver_proj FOREIGN KEY (project_id) REFERENCES projects(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE work_items (
  id           BIGINT PRIMARY KEY AUTO_INCREMENT,
  project_id   BIGINT NOT NULL,
  type         ENUM('Feature','UserStory','Bug','Support') NOT NULL,
  title        VARCHAR(512) NOT NULL,
  description  MEDIUMTEXT,
  state        ENUM('New','Active','Resolved','Closed') NOT NULL DEFAULT 'New',
  assignee_id  BIGINT NULL,
  iteration_id BIGINT NULL,
  version_id   BIGINT NULL,
  priority     INT NOT NULL DEFAULT 2,
  created_by   BIGINT NOT NULL,
  created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  KEY idx_wi_filter (project_id, iteration_id, version_id, type, state),
  KEY idx_wi_assignee (project_id, assignee_id),
  CONSTRAINT fk_wi_proj FOREIGN KEY (project_id) REFERENCES projects(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE work_item_links (
  id            BIGINT PRIMARY KEY AUTO_INCREMENT,
  work_item_id  BIGINT NOT NULL,
  link_type     ENUM('pull_request','commit','pipeline_run') NOT NULL,
  target_id     VARCHAR(64) NOT NULL,
  repo_id       BIGINT NULL,
  created_at    DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_wil (work_item_id, link_type, target_id),
  KEY idx_wil_target (link_type, target_id),
  CONSTRAINT fk_wil_wi FOREIGN KEY (work_item_id) REFERENCES work_items(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
