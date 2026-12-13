CREATE TABLE IF NOT EXISTS op_manuscripts_create (
    id             INTEGER PRIMARY KEY,
    root_folder    TEXT NOT NULL,
    context_folder TEXT NOT NULL,
    full_path      TEXT NOT NULL,
    relative_path  TEXT NOT NULL,
    base_name      TEXT NOT NULL,
    title          TEXT NOT NULL,
    slug           TEXT NOT NULL,
    project_type   TEXT NOT NULL,
    context        TEXT NOT NULL,
    part           INTEGER NOT NULL DEFAULT 0,
    file_index     INTEGER NOT NULL DEFAULT 0,
    version        INTEGER NOT NULL,
    created_at     TEXT NOT NULL,
    updated_at     TEXT NOT NULL,

    UNIQUE (full_path),
    UNIQUE (relative_path),
    UNIQUE (context, file_index, version)
);
