package api

import (
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"github.com/go-chi/chi/v5"
)

// Removes my reaction from a message. If there is none, nothing changes.
func (rt *_router) uncommentMessage(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	userID, conversationID, ok := rt.authenticateMember(w, r)
	if !ok {
		return
	}
	messageID := chi.URLParam(r, "messageId")
	if !rt.checkMessage(w, r, conversationID, messageID) {
		return
	}

	// Remove the reaction
	if err := rt.db.DeleteReaction(messageID, userID); err != nil {
		ctx.Logger.WithError(err).Error("cannot remove the reaction")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	w.WriteHeader(http.StatusNoContent)
}
