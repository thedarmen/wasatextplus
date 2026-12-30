package api

import (
	"encoding/json"
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

// readMarker is the JSON body with the last message I have read.
type readMarker struct {
	MessageID string `json:"messageId"`
}

// Saves that the user has read a conversation up to a message.
func (rt *_router) setReadMarker(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	// Who is asking? And is this user in the conversation?
	userID, conversationID, ok := rt.authenticateMember(w, r)
	if !ok {
		return
	}

	// Read the body. The message must be in this conversation
	var body readMarker
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.MessageID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if !rt.checkMessage(w, r, conversationID, body.MessageID) {
		return
	}

	// Save the marker
	if err := rt.db.SetReadMarker(conversationID, userID, body.MessageID); err != nil {
		ctx.Logger.WithError(err).Error("cannot save the read marker")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	w.WriteHeader(http.StatusNoContent)
}
