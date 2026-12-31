package api

import (
	"database/sql"
	"errors"
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"github.com/go-chi/chi/v5"
)

// authenticateGroup is like authenticateMember, but for the paths /groups/{groupId}/... It also checks that the
// conversation is a group: a private chat cannot be renamed or left.
func (rt *_router) authenticateGroup(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	ctx := reqcontext.FromContext(r.Context())

	userID, ok := rt.authenticate(w, r)
	if !ok {
		return "", "", false
	}

	// GetConversation finds only the conversations of this user
	found, err := rt.db.GetConversation(chi.URLParam(r, "groupId"), userID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger.WithError(err).Error("cannot get the group")
		w.WriteHeader(http.StatusInternalServerError)
		return "", "", false
	}
	if err != nil || found.Type != "group" {
		w.WriteHeader(http.StatusNotFound)
		return "", "", false
	}
	return userID, found.ID, true
}
