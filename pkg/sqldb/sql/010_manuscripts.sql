CREATE TABLE IF NOT EXISTS manuscripts (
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
    UNIQUE (context, file_index, version),

    CHECK (project_type IN ('standalone', 'chaptered', 'parted')),
    CHECK (part BETWEEN 0 AND 99),
    CHECK (file_index >= 0),
    CHECK (version > 0),
    CHECK (updated_at >= created_at)
);

CREATE INDEX IF NOT EXISTS idx_manuscripts_part_index_version
    ON manuscripts (part, file_index, version);

CREATE INDEX IF NOT EXISTS idx_manuscripts_base_name
    ON manuscripts (base_name);
