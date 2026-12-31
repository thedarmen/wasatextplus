package api

import (
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"github.com/go-chi/chi/v5"
)

// Adds a user to a group. If the user is already in the group, nothing changes.
func (rt *_router) addToGroup(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	_, groupID, ok := rt.authenticateGroup(w, r)
	if !ok {
		return
	}

	// Checks if the new member exists
	newMemberID := chi.URLParam(r, "userId")
	exists, err := rt.db.UserExists(newMemberID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot check the new member")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if err := rt.db.AddToGroup(groupID, newMemberID); err != nil {
		ctx.Logger.WithError(err).Error("cannot add the new member")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
