package eventBookingBaseAPIProvider

import (
	"go-practice/apis/db"
	"go-practice/apis/routes"

	"github.com/gin-gonic/gin"
)

func New() {

	// Initialize the database
	db.InitDB()

	// Set the server
	server := gin.Default()

	// Register the routes
	routes.RegisterRoutes(server)

	// Listen and serve on http://localhost:8080
	server.Run(":8080")

}
