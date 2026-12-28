package api

import (
	"net/http"
	"strings"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

// authenticate finds out who is sending the request, using the Authorization header. It returns the ID of the user.
// If the user is unknown, it sends the error to the client and returns false: the handler must stop.
func (rt *_router) authenticate(w http.ResponseWriter, r *http.Request) (string, bool) {
	ctx := reqcontext.FromContext(r.Context())

	// The header looks like "Bearer 4714d04d-0985-4228-9a30-df1bab8e64b2"
	id, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found {
		w.WriteHeader(http.StatusUnauthorized)
		return "", false
	}

	exists, err := rt.db.UserExists(id)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot check the user")
		w.WriteHeader(http.StatusInternalServerError)
		return "", false
	}
	if !exists {
		w.WriteHeader(http.StatusUnauthorized)
		return "", false
	}
	return id, true
}
