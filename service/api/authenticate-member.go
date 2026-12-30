package api

import (
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"github.com/go-chi/chi/v5"
)

// authenticateMember is for the paths /conversations/{conversationId}/... It finds out who is asking, like
// authenticate, and checks that this user is in the conversation. It returns the ID of the user and of the
// conversation. If something is wrong, it sends the error and returns false: the handler must stop.
func (rt *_router) authenticateMember(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	ctx := reqcontext.FromContext(r.Context())

	userID, ok := rt.authenticate(w, r)
	if !ok {
		return "", "", false
	}

	conversationID := chi.URLParam(r, "conversationId")
	member, err := rt.db.IsMember(conversationID, userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot check the member")
		w.WriteHeader(http.StatusInternalServerError)
		return "", "", false
	}
	if !member {
		w.WriteHeader(http.StatusNotFound)
		return "", "", false
	}
	return userID, conversationID, true
}
