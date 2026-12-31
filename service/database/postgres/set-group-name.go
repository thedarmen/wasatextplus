package postgres

// Changes the name of a group.
func (db *postgresDB) SetGroupName(id string, name string) error {
	_, err := db.c.Exec("UPDATE conversations SET name = $2 WHERE id = $1 AND type = 'group'", id, name)
	return err
}
