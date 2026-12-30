package api

import (
	"net/http"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

// conversationList is the JSON answer with my conversations.
type conversationList struct {
	Conversations []conversation `json:"conversations"`
}

// Returns the private chats and groups of the user who asks, the one with the latest message first.
func (rt *_router) getMyConversations(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	// Who is asking?
	userID, ok := rt.authenticate(w, r)
	if !ok {
		return
	}

	// The messages are arriving in the app now: mark them as received (two grey checkmarks)
	if err := rt.db.SetReceived(userID); err != nil {
		ctx.Logger.WithError(err).Error("cannot mark the messages as received")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Ask the database
	found, err := rt.db.GetConversations(userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the conversations")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	answer := conversationList{Conversations: []conversation{}}
	for _, c := range found {
		answer.Conversations = append(answer.Conversations, toConversation(c))
	}
	sendJSON(w, ctx, http.StatusOK, answer)
}
