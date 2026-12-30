package api

import (
	"encoding/json"
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

// newConversation is the JSON body with the user to chat with.
type newConversation struct {
	UserID string `json:"userId"`
}

// Opens the private chat with another user. If it does not exist, it is created.
func (rt *_router) startConversation(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	// Who is asking?
	userID, ok := rt.authenticate(w, r)
	if !ok {
		return
	}

	// Read the body. A chat with myself is not allowed
	var body newConversation
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.UserID == "" || body.UserID == userID {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Does the other user exist?
	exists, err := rt.db.UserExists(body.UserID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot check the other user")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Find or create the chat
	id, created, err := rt.db.StartConversation(userID, body.UserID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot start the conversation")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Read the chat as it appears in my list
	chat, err := rt.db.GetConversation(id, userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the conversation")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	sendJSON(w, ctx, status, toConversation(chat))
}
