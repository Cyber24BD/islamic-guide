-- Core schema owned by the store/runtime (not by any feature module). Schema only.
CREATE TABLE settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE attachments (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    owner_module TEXT NOT NULL,
    owner_id     INTEGER NOT NULL,
    file_name    TEXT NOT NULL,
    mime         TEXT NOT NULL DEFAULT '',
    size         INTEGER NOT NULL DEFAULT 0,
    sha256       TEXT NOT NULL DEFAULT '',
    storage_path TEXT NOT NULL,
    created_at   TEXT NOT NULL
);
CREATE INDEX idx_attachments_owner ON attachments(owner_module, owner_id);

CREATE TABLE tags (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL UNIQUE COLLATE NOCASE,
    color      TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE TABLE tag_links (
    tag_id        INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    entity_module TEXT NOT NULL,
    entity_id     INTEGER NOT NULL,
    PRIMARY KEY (tag_id, entity_module, entity_id)
);

CREATE TABLE activity_log (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    entity_module TEXT NOT NULL,
    entity_id     INTEGER NOT NULL DEFAULT 0,
    kind          TEXT NOT NULL,
    message       TEXT NOT NULL DEFAULT '',
    actor         TEXT NOT NULL DEFAULT 'user',
    created_at    TEXT NOT NULL
);
CREATE INDEX idx_activity_created ON activity_log(created_at DESC);

CREATE TABLE audit_log (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    actor       TEXT NOT NULL,
    session_id  INTEGER NOT NULL DEFAULT 0,
    tool_name   TEXT NOT NULL,
    module      TEXT NOT NULL,
    kind        TEXT NOT NULL,
    entity_id   INTEGER NOT NULL DEFAULT 0,
    args_json   TEXT NOT NULL DEFAULT '{}',
    before_json TEXT,
    after_json  TEXT,
    status      TEXT NOT NULL,
    error       TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    undone_at   TEXT
);
CREATE INDEX idx_audit_created ON audit_log(created_at DESC);

CREATE TABLE content_packs (
    pack_id      TEXT PRIMARY KEY,
    version      TEXT NOT NULL,
    kind         TEXT NOT NULL,
    language     TEXT NOT NULL DEFAULT '',
    title        TEXT NOT NULL DEFAULT '',
    source       TEXT NOT NULL DEFAULT '',
    license      TEXT NOT NULL DEFAULT '',
    checksum     TEXT NOT NULL,
    installed_at TEXT NOT NULL,
    size_bytes   INTEGER NOT NULL DEFAULT 0,
    enabled      INTEGER NOT NULL DEFAULT 1,
    row_count    INTEGER NOT NULL DEFAULT 0,
    bundled      INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE ai_providers (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    name               TEXT NOT NULL,
    base_url           TEXT NOT NULL,
    key_ref            TEXT NOT NULL DEFAULT '',
    default_model      TEXT NOT NULL DEFAULT '',
    enabled            INTEGER NOT NULL DEFAULT 1,
    is_keyroute_preset INTEGER NOT NULL DEFAULT 0,
    created_at         TEXT NOT NULL,
    updated_at         TEXT NOT NULL
);

CREATE TABLE ai_models (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    provider_id    INTEGER NOT NULL REFERENCES ai_providers(id) ON DELETE CASCADE,
    model_id       TEXT NOT NULL,
    display_name   TEXT NOT NULL DEFAULT '',
    enabled        INTEGER NOT NULL DEFAULT 1,
    supports_tools INTEGER NOT NULL DEFAULT 1,
    context_limit  INTEGER NOT NULL DEFAULT 0,
    fetched_at     TEXT NOT NULL,
    UNIQUE (provider_id, model_id)
);

CREATE TABLE ai_chat_sessions (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    title        TEXT NOT NULL DEFAULT '',
    provider_id  INTEGER NOT NULL DEFAULT 0,
    model        TEXT NOT NULL DEFAULT '',
    auto_approve INTEGER NOT NULL DEFAULT 0,
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL
);

CREATE TABLE ai_chat_messages (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id        INTEGER NOT NULL REFERENCES ai_chat_sessions(id) ON DELETE CASCADE,
    role              TEXT NOT NULL,
    content           TEXT NOT NULL DEFAULT '',
    tool_call_id      TEXT NOT NULL DEFAULT '',
    tool_name         TEXT NOT NULL DEFAULT '',
    tool_args_json    TEXT NOT NULL DEFAULT '',
    tool_result_json  TEXT NOT NULL DEFAULT '',
    tool_calls_json   TEXT NOT NULL DEFAULT '[]',
    approval_status   TEXT NOT NULL DEFAULT 'none',
    status            TEXT NOT NULL DEFAULT 'done',
    citations_json    TEXT NOT NULL DEFAULT '[]',
    created_at        TEXT NOT NULL
);
CREATE INDEX idx_ai_messages_session ON ai_chat_messages(session_id, id);

CREATE TABLE mcp_servers (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    name         TEXT NOT NULL,
    transport    TEXT NOT NULL,
    command      TEXT NOT NULL DEFAULT '',
    args_json    TEXT NOT NULL DEFAULT '[]',
    env_json     TEXT NOT NULL DEFAULT '{}',
    cwd          TEXT NOT NULL DEFAULT '',
    url          TEXT NOT NULL DEFAULT '',
    headers_json TEXT NOT NULL DEFAULT '{}',
    enabled      INTEGER NOT NULL DEFAULT 1,
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL
);

CREATE TABLE mcp_server_tools (
    server_id   INTEGER NOT NULL REFERENCES mcp_servers(id) ON DELETE CASCADE,
    tool_name   TEXT NOT NULL,
    enabled     INTEGER NOT NULL DEFAULT 1,
    schema_json TEXT NOT NULL DEFAULT '{}',
    PRIMARY KEY (server_id, tool_name)
);

CREATE TABLE local_tokens (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    name         TEXT NOT NULL,
    token_ref    TEXT NOT NULL,
    prefix       TEXT NOT NULL DEFAULT '',
    enabled      INTEGER NOT NULL DEFAULT 1,
    created_at   TEXT NOT NULL,
    last_used_at TEXT
);

CREATE TABLE mcp_call_log (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    direction   TEXT NOT NULL,
    server_name TEXT NOT NULL DEFAULT '',
    tool_name   TEXT NOT NULL,
    status      TEXT NOT NULL,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    error       TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL
);
CREATE INDEX idx_mcp_call_created ON mcp_call_log(created_at DESC);

CREATE TABLE backup_runs (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    path       TEXT NOT NULL,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    trigger    TEXT NOT NULL,
    status     TEXT NOT NULL,
    error      TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);
CREATE INDEX idx_backup_runs_created ON backup_runs(created_at DESC);
