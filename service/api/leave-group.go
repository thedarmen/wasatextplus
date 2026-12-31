package api

import (
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

func (rt *_router) leaveGroup(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	userID, groupID, ok := rt.authenticateGroup(w, r)
	if !ok {
		return
	}

	if err := rt.db.LeaveGroup(groupID, userID); err != nil {
		ctx.Logger.WithError(err).Error("cannot leave the group")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
