package postgres

// Tells if a message is in this conversation.
func (db *postgresDB) MessageExists(conversationID string, messageID string) (bool, error) {
	var exists bool
	err := db.c.QueryRow("SELECT EXISTS (SELECT 1 FROM messages WHERE id = $1 AND conversation_id = $2)",
		messageID, conversationID).Scan(&exists)
	return exists, err
}
