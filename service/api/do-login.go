package api

import (
	"encoding/json"
	"net/http"
	"unicode/utf8"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

// userName is the JSON body with a username (UserName in api.yaml).
type userName struct {
	Name string `json:"name"`
}

// loginResult is the JSON answer of the login.
type loginResult struct {
	Identifier string `json:"identifier"`
}

// doLogin logs in the user. If the name is new, the user is created.
func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	// 1. Read the body
	var body userName
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// 2. Check the name
	length := utf8.RuneCountInString(body.Name)
	if length < 3 || length > 16 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// 3. Ask the database
	id, err := rt.db.DoLogin(body.Name)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot log in the user")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// 4. Send the answer
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(loginResult{Identifier: id}); err != nil {
		ctx.Logger.WithError(err).Error("cannot encode the response")
	}
}
