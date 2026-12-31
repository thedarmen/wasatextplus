package postgres

import (
	"database/sql"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"
)

// selectMessages reads messages with their sender and the message they reply to. $1 is the conversation, $2 is me.
const selectMessages = `
	SELECT m.id, m.sent_at, COALESCE(m.text, ''), m.forwarded,
	       sender.id, sender.name,
	       reply.id, reply_sender.name, reply.sent_at, COALESCE(left(reply.text, 100), ''),
	       CASE
	           WHEN m.sender_id <> $2 THEN ''
	           WHEN others.read_up_to >= m.position THEN 'read'
	           WHEN others.received_up_to >= m.position THEN 'received'
	           ELSE 'sent'
	       END
	FROM messages m
	JOIN users sender ON sender.id = m.sender_id
	LEFT JOIN messages reply ON reply.id = m.reply_to
	LEFT JOIN users reply_sender ON reply_sender.id = reply.sender_id
	-- The member who is furthest behind decides the checkmarks
	CROSS JOIN LATERAL (
	    SELECT min(received_up_to) AS received_up_to, min(read_up_to) AS read_up_to
	    FROM members
	    WHERE conversation_id = m.conversation_id AND user_id <> m.sender_id
	) others
	WHERE m.conversation_id = $1`

// Returns the last messages of a conversation, newest first. If before is not empty, only messages older than it.
func (db *postgresDB) GetMessages(conversationID string, me string, before string, limit int) ([]database.Message, error) {
	return db.readMessages(selectMessages+`
		AND ($3 = '' OR m.position < (SELECT position FROM messages WHERE id = $3))
		ORDER BY m.position DESC
		LIMIT $4`, conversationID, me, before, limit)
}

// Returns one message of a conversation.
func (db *postgresDB) GetMessage(conversationID string, me string, id string) (database.Message, error) {
	messages, err := db.readMessages(selectMessages+" AND m.id = $3", conversationID, me, id)
	if err != nil {
		return database.Message{}, err
	}
	if len(messages) == 0 {
		return database.Message{}, sql.ErrNoRows
	}
	return messages[0], nil
}

// Runs a query made with selectMessages and reads the rows one by one.
func (db *postgresDB) readMessages(query string, args ...any) ([]database.Message, error) {
	rows, err := db.c.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []database.Message
	for rows.Next() {
		var m database.Message
		// These can be NULL, because not every message is a reply
		var replyID, replySender sql.NullString
		var replyTime sql.NullTime
		var replySnippet string
		err := rows.Scan(&m.ID, &m.SentAt, &m.Text, &m.Forwarded, &m.Sender.ID, &m.Sender.Name,
			&replyID, &replySender, &replyTime, &replySnippet, &m.Status)
		if err != nil {
			return nil, err
		}
		if replyID.Valid {
			m.ReplyTo = &database.MessagePreview{
				ID: replyID.String, SenderName: replySender.String, SentAt: replyTime.Time, Snippet: replySnippet,
			}
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return messages, db.addReactions(messages)
}
