package api

import (
	"net/http"
	"strconv"

	"git.sapienzaapps.it/fantasticcoffee/fantastic-coffee-decaffeinated/service/api/reqcontext"
)

// conversationDetails is an open conversation (ConversationDetails in api.yaml).
type conversationDetails struct {
	Conversation conversation `json:"conversation"`
	Members      []user       `json:"members"`
	Messages     []message    `json:"messages"`
}

// Returns a conversation with its members and its messages, newest message first.
func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	// Who is asking? And is this user in the conversation?
	userID, conversationID, ok := rt.authenticateMember(w, r)
	if !ok {
		return
	}

	// Read limit from the URL: from 1 to 100, 50 if it is missing
	query := r.URL.Query()
	limit := 50
	if query.Has("limit") {
		var err error
		limit, err = strconv.Atoi(query.Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}

	// Read before from the URL: it must be a message of this conversation
	before := query.Get("before")
	if before != "" && !rt.checkMessage(w, r, conversationID, before) {
		return
	}

	// Ask the database
	found, err := rt.db.GetConversation(conversationID, userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the conversation")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	members, err := rt.db.GetMembers(conversationID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the members")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	messages, err := rt.db.GetMessages(conversationID, userID, before, limit)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the messages")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Send the answer
	answer := conversationDetails{Conversation: toConversation(found), Members: []user{}, Messages: []message{}}
	for _, u := range members {
		answer.Members = append(answer.Members, toUser(u))
	}
	for _, m := range messages {
		answer.Messages = append(answer.Messages, toMessage(m))
	}
	sendJSON(w, ctx, http.StatusOK, answer)
}
