CREATE TABLE IF NOT EXISTS projects (
    id           INTEGER PRIMARY KEY CHECK (id = 1),
    root_folder  TEXT NOT NULL UNIQUE,
    title        TEXT NOT NULL,
    slug         TEXT NOT NULL,
    project_type TEXT NOT NULL,
    parts        INTEGER NOT NULL DEFAULT 0,
    author       TEXT NOT NULL,
    email        TEXT NOT NULL DEFAULT '',
    phone        TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL,

    CHECK (project_type IN ('standalone', 'chaptered', 'parted')),
    CHECK (parts BETWEEN 0 AND 99),
    CHECK (
        (project_type = 'parted' AND parts > 0)
        OR
        (project_type IN ('standalone', 'chaptered') AND parts = 0)
    ),
    CHECK (updated_at >= created_at)
);
