package postgres

// Deletes a message for everyone. Its reactions are deleted too.
func (db *postgresDB) DeleteMessage(id string) error {
	_, err := db.c.Exec("DELETE FROM messages WHERE id = $1", id)
	return err
}
