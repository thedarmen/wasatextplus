package api

import (
	"encoding/json"
	"net/http"
	"unicode/utf8"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"
)

// newMessage is the JSON body with the message to send (NewMessage in api.yaml).
type newMessage struct {
	Text      string `json:"text"`
	ReplyToID string `json:"replyToId"`
}

// Sends a message to a private chat or a group.
func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	// Who is asking? And is this user in the conversation?
	userID, conversationID, ok := rt.authenticateMember(w, r)
	if !ok {
		return
	}

	// Read the body and check the text
	var body newMessage
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	length := utf8.RuneCountInString(body.Text)
	if length < 1 || length > 4096 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// If it is a reply, the first message must be in the same conversation
	if body.ReplyToID != "" && !rt.checkMessage(w, r, conversationID, body.ReplyToID) {
		return
	}

	// Save the message, then read it back with its time and sender
	id, err := rt.db.SendMessage(conversationID, userID, database.NewMessage{Text: body.Text, ReplyTo: body.ReplyToID})
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot send the message")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	sent, err := rt.db.GetMessage(conversationID, userID, id)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the new message")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	sendJSON(w, ctx, http.StatusCreated, toMessage(sent))
}
