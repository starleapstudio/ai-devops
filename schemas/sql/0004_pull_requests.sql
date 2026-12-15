-- Pull requests, assignees, reviews
CREATE TABLE pull_requests (
  id               BIGINT PRIMARY KEY AUTO_INCREMENT,
  repo_id          BIGINT NOT NULL,
  number           INT NOT NULL,
  title            VARCHAR(512) NOT NULL,
  description      MEDIUMTEXT,
  source_branch    VARCHAR(255) NOT NULL,
  target_branch    VARCHAR(255) NOT NULL,
  author_id        BIGINT NOT NULL,
  status           ENUM('active','completed','abandoned') NOT NULL DEFAULT 'active',
  merge_commit_sha CHAR(40) NULL,
  created_at       DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at       DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_pr_num (repo_id, number),
  KEY idx_pr_list (repo_id, status, updated_at),
  KEY idx_pr_author (author_id, status),
  CONSTRAINT fk_pr_repo FOREIGN KEY (repo_id) REFERENCES repositories(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE pull_request_assignees (
  pr_id   BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  PRIMARY KEY (pr_id, user_id),
  CONSTRAINT fk_pra_pr FOREIGN KEY (pr_id) REFERENCES pull_requests(id),
  CONSTRAINT fk_pra_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE pull_request_reviews (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  pr_id       BIGINT NOT NULL,
  reviewer_id BIGINT NOT NULL,
  state       ENUM('approved','commented','rejected') NOT NULL,
  body        TEXT,
  created_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_rev_pr (pr_id),
  CONSTRAINT fk_rev_pr FOREIGN KEY (pr_id) REFERENCES pull_requests(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
