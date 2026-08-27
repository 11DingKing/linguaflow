-- 0001_init.sql — LinguaFlow initial schema.
-- Timestamps are stored as UTC RFC3339Nano TEXT so lexicographic ordering
-- matches chronological ordering. Foreign keys are enforced at the connection
-- level via PRAGMA foreign_keys = ON.

CREATE TABLE users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    email         TEXT    NOT NULL UNIQUE,
    password_hash TEXT    NOT NULL,
    display_name  TEXT    NOT NULL,
    role          TEXT    NOT NULL,
    status        TEXT    NOT NULL DEFAULT 'active',
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL,
    version       INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE sessions (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash   TEXT    NOT NULL UNIQUE,
    expires_at   TEXT    NOT NULL,
    revoked_at   TEXT,
    last_seen_at TEXT    NOT NULL,
    created_at   TEXT    NOT NULL,
    ip_address   TEXT    NOT NULL DEFAULT '',
    user_agent   TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX idx_sessions_expires ON sessions(expires_at);
CREATE INDEX idx_sessions_user ON sessions(user_id);

CREATE TABLE projects (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_id INTEGER NOT NULL REFERENCES users(id),
    title       TEXT    NOT NULL,
    source_lang TEXT    NOT NULL,
    target_lang TEXT    NOT NULL,
    status      TEXT    NOT NULL,
    priority    TEXT    NOT NULL,
    deadline    TEXT    NOT NULL,
    total_words INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT    NOT NULL,
    updated_at  TEXT    NOT NULL,
    version     INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_projects_status_deadline ON projects(status, deadline);
CREATE INDEX idx_projects_customer ON projects(customer_id);

CREATE TABLE project_documents (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id   INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    filename     TEXT    NOT NULL,
    content      TEXT    NOT NULL,
    word_count   INTEGER NOT NULL,
    content_hash TEXT    NOT NULL,
    status       TEXT    NOT NULL,
    created_at   TEXT    NOT NULL,
    updated_at   TEXT    NOT NULL,
    version      INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_documents_project ON project_documents(project_id);

CREATE TABLE assignments (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id   INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    document_id  INTEGER NOT NULL UNIQUE REFERENCES project_documents(id) ON DELETE CASCADE,
    linguist_id  INTEGER NOT NULL REFERENCES users(id),
    reviewer_id  INTEGER NOT NULL DEFAULT 0,
    status       TEXT    NOT NULL,
    assigned_at  TEXT    NOT NULL,
    due_at       TEXT    NOT NULL,
    claimed_at   TEXT,
    submitted_at TEXT,
    completed_at TEXT,
    created_at   TEXT    NOT NULL,
    updated_at   TEXT    NOT NULL,
    version      INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_assignments_linguist ON assignments(linguist_id, status);
CREATE INDEX idx_assignments_project ON assignments(project_id);

CREATE TABLE translations (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    assignment_id INTEGER NOT NULL REFERENCES assignments(id) ON DELETE CASCADE,
    linguist_id   INTEGER NOT NULL REFERENCES users(id),
    content       TEXT    NOT NULL,
    status        TEXT    NOT NULL,
    submitted_at  TEXT,
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL,
    version       INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_translations_assignment ON translations(assignment_id);

CREATE TABLE reviews (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    assignment_id INTEGER NOT NULL UNIQUE REFERENCES assignments(id) ON DELETE CASCADE,
    reviewer_id   INTEGER NOT NULL REFERENCES users(id),
    verdict       TEXT    NOT NULL,
    score         INTEGER NOT NULL,
    comment       TEXT    NOT NULL DEFAULT '',
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL,
    version       INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE audit_events (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    actor_id    INTEGER NOT NULL,
    action      TEXT    NOT NULL,
    object_type TEXT    NOT NULL,
    object_id   INTEGER NOT NULL,
    result      TEXT    NOT NULL DEFAULT '',
    request_id  TEXT    NOT NULL DEFAULT '',
    created_at  TEXT    NOT NULL
);
CREATE INDEX idx_audit_actor ON audit_events(actor_id);
CREATE INDEX idx_audit_object ON audit_events(object_type, object_id);

CREATE TABLE idempotency_keys (
    key           TEXT PRIMARY KEY,
    request_hash  TEXT    NOT NULL,
    response_body TEXT    NOT NULL DEFAULT '',
    status_code   INTEGER NOT NULL DEFAULT 0,
    created_at    TEXT    NOT NULL,
    expires_at    TEXT    NOT NULL
);
CREATE INDEX idx_idempotency_expires ON idempotency_keys(expires_at);

CREATE TABLE worker_jobs (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    job_key      TEXT    NOT NULL UNIQUE,
    kind         TEXT    NOT NULL,
    payload      TEXT    NOT NULL DEFAULT '',
    status       TEXT    NOT NULL,
    attempts     INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 3,
    next_run_at  TEXT    NOT NULL,
    last_error   TEXT    NOT NULL DEFAULT '',
    created_at   TEXT    NOT NULL,
    updated_at   TEXT    NOT NULL,
    version      INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_jobs_status_next ON worker_jobs(status, next_run_at);

CREATE TABLE linguist_profiles (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    linguist_id     INTEGER NOT NULL UNIQUE REFERENCES users(id),
    max_concurrent  INTEGER NOT NULL DEFAULT 3,
    active_load     INTEGER NOT NULL DEFAULT 0,
    completed_count INTEGER NOT NULL DEFAULT 0,
    created_at      TEXT    NOT NULL,
    updated_at      TEXT    NOT NULL,
    version         INTEGER NOT NULL DEFAULT 1
);
