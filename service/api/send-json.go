package api

import (
	"encoding/json"
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

// Sends an answer with this status code and this value as JSON.
func sendJSON(w http.ResponseWriter, ctx reqcontext.RequestContext, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		ctx.Logger.WithError(err).Error("cannot encode the response")
	}
}
