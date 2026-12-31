package postgres

import "git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"

// Saves the reaction of a user to a message. If there is already one, the emoji is replaced.
func (db *postgresDB) SetReaction(messageID string, userID string, emoji string) error {
	_, err := db.c.Exec(`
		INSERT INTO reactions (message_id, user_id, emoji) VALUES ($1, $2, $3)
		ON CONFLICT (message_id, user_id) DO UPDATE SET emoji = EXCLUDED.emoji`,
		messageID, userID, emoji)
	return err
}

// Removes the reaction of a user from a message. If there is none, nothing changes.
func (db *postgresDB) DeleteReaction(messageID string, userID string) error {
	_, err := db.c.Exec("DELETE FROM reactions WHERE message_id = $1 AND user_id = $2", messageID, userID)
	return err
}

// Finds the reactions to these messages and puts them inside the messages. It is one query for all of them.
func (db *postgresDB) addReactions(messages []database.Message) error {
	// Remember where each message is in the list
	ids := make([]string, len(messages))
	index := make(map[string]int)
	for i, m := range messages {
		ids[i] = m.ID
		index[m.ID] = i
	}

	rows, err := db.c.Query(`
		SELECT reactions.message_id, users.id, users.name, reactions.emoji
		FROM reactions
		JOIN users ON users.id = reactions.user_id
		WHERE reactions.message_id = ANY($1)
		ORDER BY users.name`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var messageID string
		var r database.Reaction
		if err := rows.Scan(&messageID, &r.User.ID, &r.User.Name, &r.Emoji); err != nil {
			return err
		}
		i := index[messageID]
		messages[i].Reactions = append(messages[i].Reactions, r)
	}
	return rows.Err()
}
