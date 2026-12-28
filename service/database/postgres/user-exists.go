package postgres

// UserExists tells if there is a user with this ID.
func (db *postgresDB) UserExists(id string) (bool, error) {
	var exists bool
	err := db.c.QueryRow("SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)", id).Scan(&exists)
	return exists, err
}
