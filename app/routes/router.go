package routes

import (
	"github.com/gin-gonic/gin"
)

// Router initializes the routes for the application
func Router() *gin.Engine {
	router := gin.Default()
	// Define your routes here
	router.GET("/up", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	return router
}
