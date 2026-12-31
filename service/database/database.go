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

import (
	"errors"
	"time"
)

// User is a row of the users table.
type User struct {
	ID   string
	Name string
}

// Conversation is a private chat or a group, as one user sees it in the list.
type Conversation struct {
	ID          string
	Type        string
	Name        string
	LastMessage *MessagePreview // nil if there are no messages
	UnreadCount int
}

// MessagePreview is the short version of a message.
type MessagePreview struct {
	ID         string
	SenderName string
	SentAt     time.Time
	Snippet    string
}

// Message is a message as one user sees it.
type Message struct {
	ID        string
	Sender    User
	SentAt    time.Time
	Text      string
	Forwarded bool
	ReplyTo   *MessagePreview // nil if it is not a reply
	Reactions []Reaction
	Status    string // checkmarks: sent, received or read. Empty for messages of other users
}

// Reaction is the emoji of a user on a message.
type Reaction struct {
	User  User
	Emoji string
}

// NewMessage is a message to send. ReplyTo is empty if it is not a reply.
type NewMessage struct {
	Text    string
	ReplyTo string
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

	// GetConversations returns all the conversations of a user, the one with the latest message first.
	GetConversations(me string) ([]Conversation, error)

	// GetConversation returns one conversation of a user.
	GetConversation(id string, me string) (Conversation, error)

	// CreateGroup creates a group with these users and returns its ID. If one of the users does not exist, it returns
	// ErrUserNotFound.
	CreateGroup(name string, userIDs []string) (string, error)

	// SetGroupName changes the name of a group.
	SetGroupName(id string, name string) error

	// AddToGroup adds a user to a group. If the user is already there, nothing changes.
	AddToGroup(groupID string, userID string) error

	// LeaveGroup removes a user from a group. If it was the last member, the group is deleted with its messages.
	LeaveGroup(groupID string, userID string) error

	// IsMember tells if a user is in a conversation.
	IsMember(conversationID string, userID string) (bool, error)

	// GetMembers returns the users who are in a conversation, sorted by name.
	GetMembers(conversationID string) ([]User, error)

	// SendMessage saves a new message and returns its ID.
	SendMessage(conversationID string, senderID string, message NewMessage) (string, error)

	// GetMessages returns the last messages of a conversation, newest first. If before is not empty, only messages
	// older than it.
	GetMessages(conversationID string, me string, before string, limit int) ([]Message, error)

	// GetMessage returns one message of a conversation.
	GetMessage(conversationID string, me string, id string) (Message, error)

	// MessageExists tells if a message is in this conversation.
	MessageExists(conversationID string, messageID string) (bool, error)

	// DeleteMessage deletes a message for everyone.
	DeleteMessage(id string) error

	// ForwardMessage sends an old message again, to another conversation. It returns the ID of the new message.
	ForwardMessage(messageID string, conversationID string, senderID string) (string, error)

	// SetReaction saves the reaction of a user to a message. If there is already one, the emoji is replaced.
	SetReaction(messageID string, userID string, emoji string) error

	// DeleteReaction removes the reaction of a user from a message.
	DeleteReaction(messageID string, userID string) error

	// SetReceived marks all the messages in the conversations of a user as received.
	SetReceived(userID string) error

	// SetReadMarker marks the messages of a conversation as read, up to this message.
	SetReadMarker(conversationID string, userID string, messageID string) error

	Ping() error
	Close() error
}

// ErrNameNotFound is returned by GetName when no name has been stored yet. The
// API layer translates it into an HTTP 404 response.
var ErrNameNotFound = errors.New("name not found")

// ErrNameTaken is returned when another user already has the same name.
var ErrNameTaken = errors.New("name already taken")

// ErrUserNotFound is returned when a user does not exist.
var ErrUserNotFound = errors.New("user not found")
