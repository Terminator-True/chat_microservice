package app

import (
	"chat_microservice/app/routes"
)

// App initializes the application components
func App() {
	// // Initialize models
	// models.InitModels()

	// // Initialize controllers
	// controllers.InitControllers()

	// Set up routes
	routes.Router()
}
