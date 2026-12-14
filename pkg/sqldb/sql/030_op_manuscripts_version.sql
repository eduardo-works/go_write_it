CREATE TABLE IF NOT EXISTS op_manuscripts_version (
    id              INTEGER PRIMARY KEY,
    manuscript_id   INTEGER NOT NULL,
    title           TEXT NOT NULL DEFAULT '',

    FOREIGN KEY (manuscript_id) REFERENCES manuscripts (id),
    UNIQUE (manuscript_id)
);
