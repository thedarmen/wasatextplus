package postgres

import (
	"database/sql"
	"errors"
)

// Returns the ID of the private chat between two users. If there is no chat yet, it is created and the second value
// is true.
func (db *postgresDB) StartConversation(me string, other string) (string, bool, error) {
	// Always write the smaller ID first, so that (Darmen, Maria) and (Maria, Darmen) give the same pair
	pair := me + " " + other
	if other < me {
		pair = other + " " + me
	}

	// A transaction: either everything below is saved, or nothing
	tx, err := db.c.Begin()
	if err != nil {
		return "", false, err
	}
	defer func() { _ = tx.Rollback() }()

	// Try to create the chat. If pair already exists, nothing is created and no row comes back
	var id string
	err = tx.QueryRow(`
		INSERT INTO conversations (type, pair) VALUES ('private', $1)
		ON CONFLICT (pair) DO NOTHING
		RETURNING id`, pair).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		// The chat was already there: find it
		err = tx.QueryRow("SELECT id FROM conversations WHERE pair = $1", pair).Scan(&id)
		return id, false, err
	}
	if err != nil {
		return "", false, err
	}

	// The chat is new: add the two members
	_, err = tx.Exec("INSERT INTO members (conversation_id, user_id) VALUES ($1, $2), ($1, $3)", id, me, other)
	if err != nil {
		return "", false, err
	}
	return id, true, tx.Commit()
}
