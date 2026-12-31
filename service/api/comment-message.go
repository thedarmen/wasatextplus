package api

import (
	"encoding/json"
	"net/http"
	"unicode/utf8"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"github.com/go-chi/chi/v5"
)

// newReaction is the JSON body with the emoji.
type newReaction struct {
	Emoji string `json:"emoji"`
}

// Sets my reaction to a message. If I already have one, the new one replaces it.
func (rt *_router) commentMessage(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	userID, conversationID, ok := rt.authenticateMember(w, r)
	if !ok {
		return
	}
	messageID := chi.URLParam(r, "messageId")
	if !rt.checkMessage(w, r, conversationID, messageID) {
		return
	}

	// Read the body and check the emoji
	var body newReaction
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	// One emoji can be made of several characters, so the limit is 32 and not 1
	length := utf8.RuneCountInString(body.Emoji)
	if length < 1 || length > 32 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Save the reaction
	if err := rt.db.SetReaction(messageID, userID, body.Emoji); err != nil {
		ctx.Logger.WithError(err).Error("cannot save the reaction")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	w.WriteHeader(http.StatusNoContent)
}
