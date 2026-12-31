package api

import (
	"database/sql"
	"errors"
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"github.com/go-chi/chi/v5"
)

// Deletes a message for everyone. Only its sender can do it.
func (rt *_router) deleteMessage(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	// Who is asking? And is this user in the conversation?
	userID, conversationID, ok := rt.authenticateMember(w, r)
	if !ok {
		return
	}

	// Find the message
	found, err := rt.db.GetMessage(conversationID, userID, chi.URLParam(r, "messageId"))
	if errors.Is(err, sql.ErrNoRows) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the message")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Is it mine?
	if found.Sender.ID != userID {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	// Delete it
	if err := rt.db.DeleteMessage(found.ID); err != nil {
		ctx.Logger.WithError(err).Error("cannot delete the message")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	w.WriteHeader(http.StatusNoContent)
}
