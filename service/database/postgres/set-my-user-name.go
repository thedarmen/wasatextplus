package postgres

import (
	"errors"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"
	"github.com/jackc/pgx/v5/pgconn"
)

const uniqueViolation = "23505"

// Changes the name of a user. If username taken, it returns ErrNameTaken.
func (db *postgresDB) SetMyUserName(id string, name string) error {
	_, err := db.c.Exec("UPDATE users SET name = $1 WHERE id = $2", name, id)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return database.ErrNameTaken
	}
	return err
}
