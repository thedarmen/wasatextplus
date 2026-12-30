package postgres

import "git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"

// Saves a new message and returns its ID.
func (db *postgresDB) SendMessage(conversationID string, senderID string, message database.NewMessage) (string, error) {
	var id string
	err := db.c.QueryRow(`
		INSERT INTO messages (conversation_id, sender_id, text, reply_to)
		VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''))
		RETURNING id`,
		conversationID, senderID, message.Text, message.ReplyTo).Scan(&id)
	return id, err
}
