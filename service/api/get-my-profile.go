package api

import (
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

// user is a person in the JSON answers (User in api.yaml).
type user struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
}

// Returns the user who sends the request.
func (rt *_router) getMyProfile(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	// Who is asking?
	userID, ok := rt.authenticate(w, r)
	if !ok {
		return
	}

	// Ask the database
	me, err := rt.db.GetUser(userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the profile")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	sendJSON(w, ctx, http.StatusOK, user{UserID: me.ID, Name: me.Name})
}
