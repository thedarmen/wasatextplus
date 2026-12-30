package postgres

import "git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"

// Tells if a user is in a conversation.
func (db *postgresDB) IsMember(conversationID string, userID string) (bool, error) {
	var exists bool
	err := db.c.QueryRow("SELECT EXISTS (SELECT 1 FROM members WHERE conversation_id = $1 AND user_id = $2)",
		conversationID, userID).Scan(&exists)
	return exists, err
}

// Returns the users who are in a conversation, sorted by name.
func (db *postgresDB) GetMembers(conversationID string) ([]database.User, error) {
	rows, err := db.c.Query(`
		SELECT users.id, users.name
		FROM members
		JOIN users ON users.id = members.user_id
		WHERE members.conversation_id = $1
		ORDER BY users.name`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []database.User
	for rows.Next() {
		var user database.User
		if err := rows.Scan(&user.ID, &user.Name); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}
