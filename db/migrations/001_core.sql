-- +goose Up
CREATE TABLE tbl_users (
    id TEXT PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    user_type TEXT NOT NULL DEFAULT 'SUPERUSER',
    account_status TEXT NOT NULL DEFAULT 'ACTIVE',
    first_name TEXT NOT NULL DEFAULT '',
    last_name TEXT NOT NULL DEFAULT '',
    failed_login_count INTEGER NOT NULL DEFAULT 0,
    locked_until DATETIME,
    last_login_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tbl_refresh_tokens (
    id TEXT PRIMARY KEY,
    jti_hash TEXT NOT NULL UNIQUE,
    user_id TEXT NOT NULL REFERENCES tbl_users(id) ON DELETE CASCADE,
    expires_at DATETIME NOT NULL,
    revoked_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_refresh_tokens_user_id ON tbl_refresh_tokens(user_id);

CREATE TABLE tbl_password_reset_tokens (
    id TEXT PRIMARY KEY,
    token_hash TEXT NOT NULL UNIQUE,
    user_id TEXT NOT NULL REFERENCES tbl_users(id) ON DELETE CASCADE,
    expires_at DATETIME NOT NULL,
    used_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tbl_permissions (
    id TEXT PRIMARY KEY,
    key TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT ''
);

CREATE TABLE tbl_user_type_permissions (
    user_type TEXT NOT NULL,
    permission_id TEXT NOT NULL REFERENCES tbl_permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (user_type, permission_id)
);

CREATE TABLE tbl_audit_logs (
    id TEXT PRIMARY KEY,
    user_id TEXT,
    module TEXT NOT NULL,
    activity TEXT NOT NULL,
    ip_address TEXT NOT NULL DEFAULT '',
    old_value TEXT NOT NULL DEFAULT '',
    new_value TEXT NOT NULL DEFAULT '',
    remarks TEXT NOT NULL DEFAULT '',
    record_ref TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_audit_logs_created_at ON tbl_audit_logs(created_at);
CREATE INDEX idx_audit_logs_module ON tbl_audit_logs(module);
CREATE INDEX idx_audit_logs_user_id ON tbl_audit_logs(user_id);

CREATE TABLE tbl_download_logs (
    id TEXT PRIMARY KEY,
    lesson_id TEXT NOT NULL,
    user_id TEXT,
    ip_address TEXT NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_download_logs_lesson_id ON tbl_download_logs(lesson_id);
CREATE INDEX idx_download_logs_created_at ON tbl_download_logs(created_at);

INSERT INTO tbl_permissions (id, key, description) VALUES
    ('perm-lesson-manage', 'LESSON_MANAGE', 'Create, update, delete lessons'),
    ('perm-lesson-read', 'LESSON_READ', 'View lessons'),
    ('perm-content-manage', 'CONTENT_MANAGE', 'Manage CMS content pages'),
    ('perm-content-read', 'CONTENT_READ', 'View CMS content pages'),
    ('perm-user-manage', 'USER_MANAGE', 'Manage users'),
    ('perm-audit-read', 'AUDIT_READ', 'View audit logs'),
    ('perm-media-manage', 'MEDIA_MANAGE', 'Manage media assets');

INSERT INTO tbl_user_type_permissions (user_type, permission_id) VALUES
    ('SUPERUSER', 'perm-lesson-manage'),
    ('SUPERUSER', 'perm-lesson-read'),
    ('SUPERUSER', 'perm-content-manage'),
    ('SUPERUSER', 'perm-content-read'),
    ('SUPERUSER', 'perm-user-manage'),
    ('SUPERUSER', 'perm-audit-read'),
    ('SUPERUSER', 'perm-media-manage'),
    ('EDITOR', 'perm-lesson-manage'),
    ('EDITOR', 'perm-lesson-read'),
    ('EDITOR', 'perm-content-manage'),
    ('EDITOR', 'perm-content-read'),
    ('EDITOR', 'perm-media-manage'),
    ('VIEWER', 'perm-lesson-read'),
    ('VIEWER', 'perm-content-read'),
    ('VIEWER', 'perm-audit-read');

-- +goose Down
DROP TABLE IF EXISTS tbl_download_logs;
DROP TABLE IF EXISTS tbl_audit_logs;
DROP TABLE IF EXISTS tbl_user_type_permissions;
DROP TABLE IF EXISTS tbl_permissions;
DROP TABLE IF EXISTS tbl_password_reset_tokens;
DROP TABLE IF EXISTS tbl_refresh_tokens;
DROP TABLE IF EXISTS tbl_users;
