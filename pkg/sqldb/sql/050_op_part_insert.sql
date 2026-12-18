CREATE TABLE IF NOT EXISTS op_parts_insert (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    manuscript_id INTEGER,
    part INTEGER NOT NULL CHECK (part BETWEEN 2 AND 99),
    context_folder TEXT NOT NULL,

    UNIQUE (manuscript_id),
    UNIQUE (part),
    UNIQUE (context_folder),

    FOREIGN KEY (manuscript_id)
        REFERENCES manuscripts (id)
);

CREATE TABLE IF NOT EXISTS op_parts_insert_rename (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    operation_id INTEGER NOT NULL,
    manuscript_id INTEGER NOT NULL,
    part INTEGER NOT NULL CHECK (part BETWEEN 2 AND 99),
    file_index INTEGER NOT NULL CHECK (file_index > 0),

    UNIQUE (operation_id, manuscript_id),

    FOREIGN KEY (operation_id)
        REFERENCES op_parts_insert (id)
        ON DELETE RESTRICT,

    FOREIGN KEY (manuscript_id)
        REFERENCES manuscripts (id)
);
