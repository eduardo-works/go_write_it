CREATE TABLE IF NOT EXISTS op_manuscripts_insert (
    id             INTEGER PRIMARY KEY,
    reference_id   INTEGER NOT NULL,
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
    file_index     INTEGER NOT NULL,
    version        INTEGER NOT NULL DEFAULT 1,

    FOREIGN KEY (reference_id) REFERENCES manuscripts (id),

    UNIQUE (full_path),
    UNIQUE (relative_path),
    UNIQUE (context)
);

CREATE TABLE IF NOT EXISTS op_manuscripts_insert_rename (
    id            INTEGER PRIMARY KEY,
    operation_id  INTEGER NOT NULL,
    manuscript_id INTEGER NOT NULL,

    FOREIGN KEY (operation_id)
        REFERENCES op_manuscripts_insert (id)
        ON DELETE RESTRICT,

    FOREIGN KEY (manuscript_id)
        REFERENCES manuscripts (id),

    UNIQUE (operation_id, manuscript_id)
);
