package api

import (
	"net/http"
)

// Handler returns an instance of chi.Mux that handles the APIs registered here
func (rt *_router) Handler() http.Handler {
	// Register routes
	rt.router.Post("/session", rt.doLogin)
	rt.router.Put("/users/me/name", rt.setMyUserName)
	rt.router.Get("/users/me", rt.getMyProfile)
	rt.router.Get("/users", rt.searchUsers)
	rt.router.Post("/conversations", rt.startConversation)
	rt.router.Get("/conversations", rt.getMyConversations)
	rt.router.Get("/conversations/{conversationId}", rt.getConversation)
	rt.router.Put("/conversations/{conversationId}/read-marker", rt.setReadMarker)
	rt.router.Post("/conversations/{conversationId}/messages", rt.sendMessage)
	rt.router.Delete("/conversations/{conversationId}/messages/{messageId}", rt.deleteMessage)
	rt.router.Post("/conversations/{conversationId}/messages/{messageId}/forwards", rt.forwardMessage)
	rt.router.Put("/conversations/{conversationId}/messages/{messageId}/reactions/me", rt.commentMessage)
	rt.router.Delete("/conversations/{conversationId}/messages/{messageId}/reactions/me", rt.uncommentMessage)
	rt.router.Post("/groups", rt.createGroup)
	rt.router.Put("/groups/{groupId}/name", rt.setGroupName)
	rt.router.Put("/groups/{groupId}/members/{userId}", rt.addToGroup)
	rt.router.Delete("/groups/{groupId}/members/me", rt.leaveGroup)

	rt.router.Get("/", rt.getHelloWorld)

	// Example of a route with its own middleware, attached with With(...)
	rt.router.With(rt.exampleMiddleware).Get("/context", rt.getContextReply)

	// Example data routes (read and write through the database)
	rt.router.Get("/name", rt.getName)
	rt.router.Put("/name", rt.setName)

	// Example file routes (upload and download through the object storage, with presigned URLs)
	rt.router.Get("/example-photo", rt.getExamplePhoto)
	rt.router.Put("/example-photo", rt.setExamplePhoto)

	// Special routes
	rt.router.Get("/liveness", rt.liveness)

	return rt.router
}
