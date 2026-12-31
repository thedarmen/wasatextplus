package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"unicode/utf8"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"
)

type newGroup struct {
	Name      string   `json:"name"`
	MemberIDs []string `json:"memberIds"`
}

// Creates a group with the user who asks and the given users.
func (rt *_router) createGroup(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	userID, ok := rt.authenticate(w, r)
	if !ok {
		return
	}

	var body newGroup
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	length := utf8.RuneCountInString(body.Name)
	if length < 1 || length > 50 || len(body.MemberIDs) < 1 || len(body.MemberIDs) > 999 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Create the group. I am a member too
	id, err := rt.db.CreateGroup(body.Name, append(body.MemberIDs, userID))
	if errors.Is(err, database.ErrUserNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot create the group")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Read the group as it appears in my list
	group, err := rt.db.GetConversation(id, userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the new group")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	sendJSON(w, ctx, http.StatusCreated, toConversation(group))
}
