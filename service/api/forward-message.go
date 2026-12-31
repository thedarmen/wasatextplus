package api

import (
	"encoding/json"
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"github.com/go-chi/chi/v5"
)

// forwardTarget is the JSON body with the place to forward to: a conversation or a user, not both.
type forwardTarget struct {
	ConversationID string `json:"conversationId"`
	UserID         string `json:"userId"`
}

// Sends a message again to another conversation, or to a user.
func (rt *_router) forwardMessage(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	userID, conversationID, ok := rt.authenticateMember(w, r)
	if !ok {
		return
	}
	messageID := chi.URLParam(r, "messageId")
	if !rt.checkMessage(w, r, conversationID, messageID) {
		return
	}

	// Read the body. Exactly one of the two must be there
	var body forwardTarget
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if (body.ConversationID == "") == (body.UserID == "") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Where does the message go
	targetID, ok := rt.findTarget(w, r, userID, body)
	if !ok {
		return
	}

	// Save the new message, then read it back with its time and sender
	id, err := rt.db.ForwardMessage(messageID, targetID, userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot forward the message")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	sent, err := rt.db.GetMessage(targetID, userID, id)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the new message")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	sendJSON(w, ctx, http.StatusCreated, toMessage(sent))
}

// findTarget returns the ID of the conversation to forward to. For a user, it is our private chat, which is created if
// it does not exist. If something is wrong, it sends the error and returns false: the handler must stop.
func (rt *_router) findTarget(w http.ResponseWriter, r *http.Request, me string, target forwardTarget) (string, bool) {
	ctx := reqcontext.FromContext(r.Context())

	// A chat with myself is not allowed
	if target.UserID == me {
		w.WriteHeader(http.StatusBadRequest)
		return "", false
	}

	// Am I in the other conversation? Or does the other user exist?
	var found bool
	var err error
	if target.ConversationID != "" {
		found, err = rt.db.IsMember(target.ConversationID, me)
	} else {
		found, err = rt.db.UserExists(target.UserID)
	}
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot check where to forward")
		w.WriteHeader(http.StatusInternalServerError)
		return "", false
	}
	if !found {
		w.WriteHeader(http.StatusNotFound)
		return "", false
	}
	if target.ConversationID != "" {
		return target.ConversationID, true
	}

	// Find or create the private chat with the user
	id, _, err := rt.db.StartConversation(me, target.UserID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot start the conversation")
		w.WriteHeader(http.StatusInternalServerError)
		return "", false
	}
	return id, true
}
