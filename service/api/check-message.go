package api

import (
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

// checkMessage checks that a message is in this conversation. If it is not, it sends 404 and returns false: the
// handler must stop.
func (rt *_router) checkMessage(w http.ResponseWriter, r *http.Request, conversationID string, messageID string) bool {
	ctx := reqcontext.FromContext(r.Context())

	exists, err := rt.db.MessageExists(conversationID, messageID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot check the message")
		w.WriteHeader(http.StatusInternalServerError)
		return false
	}
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		return false
	}
	return true
}
