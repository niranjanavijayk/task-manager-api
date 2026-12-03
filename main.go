package main

import (
	"log"

	"task-manager-api/routes"
)

func main() {
	r := routes.SetupRouter()

	log.Println("Task Manager API running on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
