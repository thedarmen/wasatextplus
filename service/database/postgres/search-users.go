package postgres

import "git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"

// Returns the users whose name contains this text, sorted by name. With an empty text it returns all users.
func (db *postgresDB) SearchUsers(text string) ([]database.User, error) {
	rows, err := db.c.Query(`
		SELECT id, name
		FROM users
		WHERE name ILIKE '%' || $1 || '%'
		ORDER BY name`, text)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Read the rows one by one and add each user to the list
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
