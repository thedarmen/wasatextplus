package postgres

// Marks all the messages in the conversations of a user as received.
func (db *postgresDB) SetReceived(userID string) error {
	_, err := db.c.Exec(`
		UPDATE members
		SET received_up_to = GREATEST(received_up_to, (
		    SELECT COALESCE(max(position), 0) FROM messages WHERE conversation_id = members.conversation_id
		))
		WHERE user_id = $1`, userID)
	return err
}

// Marks the messages of a conversation as read, up to this message.
func (db *postgresDB) SetReadMarker(conversationID string, userID string, messageID string) error {
	_, err := db.c.Exec(`
		UPDATE members
		SET read_up_to = GREATEST(read_up_to, m.position), received_up_to = GREATEST(received_up_to, m.position)
		FROM messages m
		WHERE m.id = $3 AND members.conversation_id = $1 AND members.user_id = $2`,
		conversationID, userID, messageID)
	return err
}
