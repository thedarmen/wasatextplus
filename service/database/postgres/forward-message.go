package postgres

// Sends an old message again, to another conversation. It returns the ID of the new message.
func (db *postgresDB) ForwardMessage(messageID string, conversationID string, senderID string) (string, error) {
	var id string
	err := db.c.QueryRow(`
		INSERT INTO messages (conversation_id, sender_id, text, forwarded)
		SELECT $2, $3, m.text, true
		FROM messages m
		WHERE id = $1
		RETURNING id`, messageID, conversationID, senderID).Scan(&id)
	return id, err
}
