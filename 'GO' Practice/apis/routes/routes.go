package routes

import (
	"go-practice/apis/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {

	// A way to attach middleware to a group of routes
	authenticated := server.Group("/")
	// A middleware gets called before the request handler function
	authenticated.Use(middlewares.Authenticate)

	// 'EVENTS' APIs
	// Handle POST request to /events
	authenticated.POST("/events", CreateEvent) // protected route
	// Handle GET request to /events
	server.GET("/events", GetEvents)
	// Handle GET request to /events/:id - dynamic path parameters
	server.GET("/events/:id", GetEvent) // protected route
	// Handle PUT request to /events/:id
	server.PUT("/events/:id", UpdateEvent) // protected route
	// Handle DELETE request to /events/:id
	server.DELETE("/events/:id", DeleteEvent) // protected route

	// 'REGISTRATIONS' APIs
	// Handle POST request to /events/:id/registrations
	authenticated.POST("/events/:id/registrations", RegisterForEvent)
	// Handle DELETE request to /events/:id/registrations
	authenticated.DELETE("/events/:id/registrations", CancelRegistration)

	// 'USERS' APIs
	// Handle POST request to /users
	server.POST("/users", SignUp)
	// Handle POST request to /login
	server.POST("/login", Login)
}
