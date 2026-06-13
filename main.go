package main

import (
	"os"
	"rapatln_backend/config"
	"rapatln_backend/controllers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// CORS configuration
	r.Use(cors.Default())

	// Connect to database
	config.ConnectDatabase()

	// Routes
	api := r.Group("/api")
	{
		// Auth
		api.POST("/register", controllers.Register)
		api.POST("/login", controllers.Login)

		// Meetings
		api.GET("/meetings", controllers.GetMeetings)
		api.GET("/meetings/:id", controllers.GetMeeting)
		api.POST("/meetings", controllers.CreateMeeting)
		api.PATCH("/meetings/:id", controllers.UpdateMeeting)
		api.DELETE("/meetings/:id", controllers.DeleteMeeting)

		// User
		api.GET("/user/:id", controllers.GetUser)
		api.PUT("/user/:id", controllers.UpdateUser)

		// Admin
		api.GET("/admin/users", controllers.GetAllUsers)
		api.DELETE("/admin/users/:id", controllers.DeleteUser)
	}

	// Serve Frontend Static Files
	r.StaticFile("/", "./fe/index.html")
	r.StaticFile("/index.html", "./fe/index.html")
	r.StaticFile("/admin.html", "./fe/admin.html")
	r.StaticFile("/app.js", "./fe/app.js")
	r.StaticFile("/admin.js", "./fe/admin.js")
	r.StaticFile("/style.css", "./fe/style.css")

	// Run the server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}
