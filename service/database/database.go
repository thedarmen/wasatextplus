/*
Package database defines the contract between the app and its data layer. All data (de)serialization (save/load) from
a persistent database is hidden behind the AppDatabase interface: the rest of the program (for example the API
handlers) depends only on that interface, never on a concrete database.

The implementation for PostgreSQL is in service/database/postgres, with its SQL and its migrations. Its constructor opens
the connection, applies pending migrations and returns an AppDatabase:

	db, err := postgres.New(ctx, "postgres://user:password@localhost:5432/decaf?sslmode=disable")
	if err != nil {
		return err
	}
	defer db.Close()

To support another database or data layer (for example sqlc or an ORM), add another package that implements
AppDatabase. See the "Database migrations" section of the README for details on migrations.
*/
package database

import "errors"

// User is a row of the users table.
type User struct {
	ID   string
	Name string
}

// AppDatabase is the high level interface for the DB
type AppDatabase interface {
	GetName() (string, error)
	SetName(name string) error

	// DoLogin returns the ID of the user with this name. If the user does not exist, it is created.
	DoLogin(name string) (string, error)

	// UserExists tells if there is a user with this ID.
	UserExists(id string) (bool, error)

	// SetMyUserName changes the name of a user. If another user has this name, it returns ErrNameTaken.
	SetMyUserName(id string, name string) error

	// GetUser returns the user with this ID.
	GetUser(id string) (User, error)

	// SearchUsers returns the users whose name contains this text, sorted by name. With an empty text it returns all
	// users.
	SearchUsers(text string) ([]User, error)

	// StartConversation returns the ID of the private chat between two users. If there is no chat yet, it is created
	// and the second value is true.
	StartConversation(me string, other string) (string, bool, error)

	Ping() error
	Close() error
}

// ErrNameNotFound is returned by GetName when no name has been stored yet. The
// API layer translates it into an HTTP 404 response.
var ErrNameNotFound = errors.New("name not found")

// ErrNameTaken is returned when another user already has the same name.
var ErrNameTaken = errors.New("name already taken")
