package postgres

// Removes a user from a group. If it was the last member, the group is deleted with its messages.
func (db *postgresDB) LeaveGroup(groupID string, userID string) error {
	tx, err := db.c.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Lock the group: if the last two members leave at the same moment, the second one waits here
	_, err = tx.Exec("SELECT id FROM conversations WHERE id = $1 FOR UPDATE", groupID)
	if err != nil {
		return err
	}

	// Remove the member
	_, err = tx.Exec("DELETE FROM members WHERE conversation_id = $1 AND user_id = $2", groupID, userID)
	if err != nil {
		return err
	}

	// If nobody is left, delete the group
	_, err = tx.Exec(`
		DELETE FROM conversations
		WHERE id = $1 AND NOT EXISTS (SELECT 1 FROM members WHERE conversation_id = $1)`, groupID)
	if err != nil {
		return err
	}
	return tx.Commit()
}
