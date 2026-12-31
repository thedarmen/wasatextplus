package postgres

// Adds a user to a group. If the user is already there, nothing changes.
func (db *postgresDB) AddToGroup(groupID string, userID string) error {
	// Both markers start from the last message, so the old messages are not unread for the new member
	_, err := db.c.Exec(`
		INSERT INTO members (conversation_id, user_id, received_up_to, read_up_to)
		SELECT $1, $2, COALESCE(max(position), 0), COALESCE(max(position), 0)
		FROM messages
		WHERE conversation_id = $1
		ON CONFLICT (conversation_id, user_id) DO NOTHING`, groupID, userID)
	return err
}
