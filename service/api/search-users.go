package api

import (
	"net/http"
	"unicode/utf8"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

// userList is the JSON answer of the search.
type userList struct {
	Users []user `json:"users"`
}

// Returns the users whose name contains the text in the URL, or all users if there is no text.
func (rt *_router) searchUsers(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	if _, ok := rt.authenticate(w, r); !ok {
		return
	}

	// Read the text from the URL (/users?name=mar) and check it
	query := r.URL.Query()
	text := query.Get("name")
	length := utf8.RuneCountInString(text)
	if query.Has("name") && (length < 1 || length > 16) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Ask the database
	found, err := rt.db.SearchUsers(text)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot search the users")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Copy the users in the JSON list and send the answer
	answer := userList{Users: []user{}}
	for _, u := range found {
		answer.Users = append(answer.Users, user{UserID: u.ID, Name: u.Name})
	}
	sendJSON(w, ctx, http.StatusOK, answer)
}
