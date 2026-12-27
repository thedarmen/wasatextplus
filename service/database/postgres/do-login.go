package postgres

// DoLogin returns the ID of the user with this name.
// If the user does not exist, it is created.
func (db *postgresDB) DoLogin(name string) (string, error) {
	var id string
	err := db.c.QueryRow(`
		INSERT INTO users (name) VALUES ($1)
		ON CONFLICT (name) DO UPDATE SET name = excluded.name
		RETURNING id`, name).Scan(&id)
	return id, err
}
