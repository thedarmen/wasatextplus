package postgres

import (
	"database/sql"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"
)

// Read the conversations of a user, as they appear in the list. $1 is the user.
const selectConversations = `
	SELECT c.id, c.type, COALESCE(c.name, other.name),
	       last.id, last.sender_name, last.sent_at, COALESCE(left(last.text, 100), ''),
	       (
	           -- Unread: messages of the others, after the last one I have read
	           SELECT count(*) FROM messages m
	           WHERE m.conversation_id = c.id AND m.sender_id <> me.user_id AND m.position > me.read_up_to
	       )
	FROM members me
	JOIN conversations c ON c.id = me.conversation_id
	-- In a private chat, the other user gives the name
	LEFT JOIN LATERAL (
	    SELECT users.name
	    FROM members JOIN users ON users.id = members.user_id
	    WHERE members.conversation_id = c.id AND members.user_id <> me.user_id
	    LIMIT 1
	) other ON c.type = 'private'
	-- The last message, if there is one
	LEFT JOIN LATERAL (
	    SELECT m.id, m.text, m.sent_at, users.name AS sender_name
	    FROM messages m JOIN users ON users.id = m.sender_id
	    WHERE m.conversation_id = c.id
	    ORDER BY m.position DESC
	    LIMIT 1
	) last ON true
	WHERE me.user_id = $1`

// Returns all the conversations of a user, the one with the latest message first.
func (db *postgresDB) GetConversations(me string) ([]database.Conversation, error) {
	return db.readConversations(selectConversations+" ORDER BY COALESCE(last.sent_at, c.created_at) DESC", me)
}

// Returns one conversation of a user.
func (db *postgresDB) GetConversation(id string, me string) (database.Conversation, error) {
	conversations, err := db.readConversations(selectConversations+" AND c.id = $2", me, id)
	if err != nil {
		return database.Conversation{}, err
	}
	if len(conversations) == 0 {
		return database.Conversation{}, sql.ErrNoRows
	}
	return conversations[0], nil
}

// Runs a query made with selectConversations and reads the rows one by one.
func (db *postgresDB) readConversations(query string, args ...any) ([]database.Conversation, error) {
	rows, err := db.c.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []database.Conversation
	for rows.Next() {
		var c database.Conversation
		// These can be NULL, because a new conversation has no messages
		var lastID, lastSender sql.NullString
		var lastTime sql.NullTime
		var lastSnippet string
		err := rows.Scan(&c.ID, &c.Type, &c.Name, &lastID, &lastSender, &lastTime, &lastSnippet, &c.UnreadCount)
		if err != nil {
			return nil, err
		}
		if lastID.Valid {
			c.LastMessage = &database.MessagePreview{
				ID: lastID.String, SenderName: lastSender.String, SentAt: lastTime.Time, Snippet: lastSnippet,
			}
		}
		conversations = append(conversations, c)
	}
	return conversations, rows.Err()
}
