package postgres

import "git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"

// Returns the user with this ID.
func (db *postgresDB) GetUser(id string) (database.User, error) {
	var user database.User
	err := db.c.QueryRow("SELECT id, name FROM users WHERE id = $1", id).Scan(&user.ID, &user.Name)
	return user, err
}
