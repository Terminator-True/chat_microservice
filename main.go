package main

import "chat_microservice/app/routes"

func main() {

	// Initialize the router
	router := routes.Router()

	// Start the server on port 8080
	router.Run(":8080")
}
