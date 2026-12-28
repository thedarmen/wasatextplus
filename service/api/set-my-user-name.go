package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"unicode/utf8"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/database"
)

// setMyUserName changes the name of the user who sends the request.
func (rt *_router) setMyUserName(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	// Who is asking
	userID, ok := rt.authenticate(w, r)
	if !ok {
		return
	}

	// Read the body
	var body userName
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Check the name
	length := utf8.RuneCountInString(body.Name)
	if length < 3 || length > 16 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Ask the database
	err := rt.db.SetMyUserName(userID, body.Name)
	if errors.Is(err, database.ErrNameTaken) {
		w.WriteHeader(http.StatusConflict)
		return
	}
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot change the username")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	w.WriteHeader(http.StatusNoContent)
}
