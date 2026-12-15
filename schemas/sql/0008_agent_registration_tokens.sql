CREATE TABLE agent_registration_tokens (
  id           BIGINT PRIMARY KEY AUTO_INCREMENT,
  pool_id      BIGINT NOT NULL,
  token_hash   CHAR(64) NOT NULL,
  token_prefix VARCHAR(12) NOT NULL,
  expires_at   DATETIME(3) NULL,
  used_at      DATETIME(3) NULL,
  created_at   DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_art_hash (token_hash),
  CONSTRAINT fk_art_pool FOREIGN KEY (pool_id) REFERENCES agent_pools(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
