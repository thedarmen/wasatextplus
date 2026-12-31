package api

import (
	"time"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"
)

type messagePreview struct {
	MessageID  string    `json:"messageId"`
	SenderName string    `json:"senderName"`
	Timestamp  time.Time `json:"timestamp"`
	Kind       string    `json:"kind"`
	Snippet    string    `json:"snippet,omitempty"`
}

type conversation struct {
	ConversationID string          `json:"conversationId"`
	Type           string          `json:"type"`
	Name           string          `json:"name"`
	LastMessage    *messagePreview `json:"lastMessage,omitempty"`
	UnreadCount    int             `json:"unreadCount"`
}

type message struct {
	MessageID string          `json:"messageId"`
	Sender    user            `json:"sender"`
	Timestamp time.Time       `json:"timestamp"`
	Text      string          `json:"text,omitempty"`
	ReplyTo   *messagePreview `json:"replyTo,omitempty"`
	Forwarded bool            `json:"forwarded"`
	Reactions []reaction      `json:"reactions"`
	Status    string          `json:"status,omitempty"`
}

type reaction struct {
	User  user   `json:"user"`
	Emoji string `json:"emoji"`
}

// The functions below copy what comes from the database into the JSON types.

func toUser(u database.User) user {
	return user{UserID: u.ID, Name: u.Name}
}

func toPreview(p *database.MessagePreview) *messagePreview {
	if p == nil {
		return nil
	}
	return &messagePreview{
		MessageID: p.ID, SenderName: p.SenderName, Timestamp: p.SentAt.UTC(), Kind: "text", Snippet: p.Snippet,
	}
}

func toConversation(c database.Conversation) conversation {
	return conversation{
		ConversationID: c.ID,
		Type:           c.Type,
		Name:           c.Name,
		LastMessage:    toPreview(c.LastMessage),
		UnreadCount:    c.UnreadCount,
	}
}

func toMessage(m database.Message) message {
	reactions := []reaction{}
	for _, r := range m.Reactions {
		reactions = append(reactions, reaction{User: toUser(r.User), Emoji: r.Emoji})
	}
	return message{
		MessageID: m.ID,
		Sender:    toUser(m.Sender),
		Timestamp: m.SentAt.UTC(),
		Text:      m.Text,
		ReplyTo:   toPreview(m.ReplyTo),
		Forwarded: m.Forwarded,
		Reactions: reactions,
		Status:    m.Status,
	}
}
