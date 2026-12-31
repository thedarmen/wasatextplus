package postgres

import (
	"slices"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"
)

// Creates a group with these users and returns its ID. If one of the users does not exist, it returns ErrUserNotFound.
func (db *postgresDB) CreateGroup(name string, userIDs []string) (string, error) {
	// Remove the IDs that are written twice: after sorting, equal IDs are neighbours
	slices.Sort(userIDs)
	userIDs = slices.Compact(userIDs)

	// A transaction: either everything below is saved, or nothing
	tx, err := db.c.Begin()
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()

	// Create the group
	var id string
	err = tx.QueryRow("INSERT INTO conversations (type, name) VALUES ('group', $1) RETURNING id", name).Scan(&id)
	if err != nil {
		return "", err
	}

	// Add the members: one row for each user that exists
	result, err := tx.Exec(`
		INSERT INTO members (conversation_id, user_id)
		SELECT $1, id FROM users WHERE id = ANY($2)`, id, userIDs)
	if err != nil {
		return "", err
	}

	// If there are fewer new rows than IDs, somebody does not exist. We stop here, and the group is not saved
	added, err := result.RowsAffected()
	if err != nil {
		return "", err
	}
	if int(added) != len(userIDs) {
		return "", database.ErrUserNotFound
	}
	return id, tx.Commit()
}
