package api

import (
	"encoding/json"
	"net/http"
	"unicode/utf8"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

type groupName struct {
	Name string `json:"name"`
}

// Changes the name of a group. Any member can do it.
func (rt *_router) setGroupName(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	_, groupID, ok := rt.authenticateGroup(w, r)
	if !ok {
		return
	}

	var body groupName
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	length := utf8.RuneCountInString(body.Name)
	if length < 1 || length > 50 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := rt.db.SetGroupName(groupID, body.Name); err != nil {
		ctx.Logger.WithError(err).Error("cannot change the group name")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
