package sandbox

import (
	"database/sql"
	"fmt"
)

// UsersByName returns the rows of the users with this name. name comes from the query string.
func UsersByName(db *sql.DB, name string) (*sql.Rows, error) {
	return db.Query(fmt.Sprintf("SELECT id, name FROM users WHERE name = '%s'", name))
}
