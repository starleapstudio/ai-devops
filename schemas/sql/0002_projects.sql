-- Projects, memberships, repositories, repo-level permission overrides
CREATE TABLE projects (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  `key`       VARCHAR(32)  NOT NULL UNIQUE,
  name        VARCHAR(128) NOT NULL,
  description TEXT,
  created_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE memberships (
  project_id BIGINT NOT NULL,
  user_id    BIGINT NOT NULL,
  role       ENUM('admin','developer','reader') NOT NULL,
  PRIMARY KEY (project_id, user_id),
  KEY idx_memb_user (user_id),
  CONSTRAINT fk_memb_proj FOREIGN KEY (project_id) REFERENCES projects(id),
  CONSTRAINT fk_memb_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE repositories (
  id             BIGINT PRIMARY KEY AUTO_INCREMENT,
  project_id     BIGINT NOT NULL,
  name           VARCHAR(128) NOT NULL,
  default_branch VARCHAR(255) NOT NULL DEFAULT 'main',
  disk_path      VARCHAR(512) NOT NULL,
  created_at     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_repo_proj_name (project_id, name),
  CONSTRAINT fk_repo_proj FOREIGN KEY (project_id) REFERENCES projects(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE repo_permissions (
  repo_id    BIGINT NOT NULL,
  user_id    BIGINT NOT NULL,
  level      ENUM('read','write','admin') NOT NULL,
  PRIMARY KEY (repo_id, user_id),
  CONSTRAINT fk_rp_repo FOREIGN KEY (repo_id) REFERENCES repositories(id),
  CONSTRAINT fk_rp_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
