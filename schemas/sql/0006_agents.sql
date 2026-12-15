-- Agent pools, agents, optional project secrets
CREATE TABLE agent_pools (
  id   BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(128) NOT NULL UNIQUE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE agents (
  id                BIGINT PRIMARY KEY AUTO_INCREMENT,
  pool_id           BIGINT NOT NULL,
  name              VARCHAR(128) NOT NULL,
  labels            JSON NOT NULL,
  status            ENUM('online','offline','busy') NOT NULL DEFAULT 'offline',
  token_hash        CHAR(64) NOT NULL,
  last_heartbeat_at DATETIME(3) NULL,
  created_at        DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_agent_poll (status, last_heartbeat_at),
  CONSTRAINT fk_agent_pool FOREIGN KEY (pool_id) REFERENCES agent_pools(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE project_secrets (
  id           BIGINT PRIMARY KEY AUTO_INCREMENT,
  project_id   BIGINT NOT NULL,
  name         VARCHAR(128) NOT NULL,
  value_enc    VARBINARY(4096) NOT NULL,
  UNIQUE KEY uk_sec (project_id, name),
  CONSTRAINT fk_sec_proj FOREIGN KEY (project_id) REFERENCES projects(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
