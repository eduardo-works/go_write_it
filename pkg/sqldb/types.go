package sqldb

import "github.com/jmoiron/sqlx"

// DB manages the SQLite database connection.
type DB struct {
	rootFolder string
	file       string
	conn       *sqlx.DB
}
