-- +goose Up
ALTER TABLE users
    ADD COLUMN failed_login_attempts INT NOT NULL DEFAULT 0,
    ADD COLUMN suspend_level INT NOT NULL DEFAULT 0,
    ADD COLUMN suspended_until DATETIME(6) NULL,
    ADD COLUMN last_anomaly_at DATETIME(6) NULL,
    ADD COLUMN disabled_reason VARCHAR(120) NULL;

ALTER TABLE refresh_sessions
    ADD COLUMN last_ip_address VARCHAR(45) NULL,
    ADD COLUMN ip_change_count INT NOT NULL DEFAULT 0,
    ADD COLUMN last_ip_change_at DATETIME(6) NULL,
    ADD COLUMN user_agent_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL,
    ADD COLUMN revoke_reason VARCHAR(64) NULL;

-- +goose Down
ALTER TABLE refresh_sessions
    DROP COLUMN revoke_reason,
    DROP COLUMN user_agent_hash,
    DROP COLUMN last_ip_change_at,
    DROP COLUMN ip_change_count,
    DROP COLUMN last_ip_address;

ALTER TABLE users
    DROP COLUMN disabled_reason,
    DROP COLUMN last_anomaly_at,
    DROP COLUMN suspended_until,
    DROP COLUMN suspend_level,
    DROP COLUMN failed_login_attempts;
