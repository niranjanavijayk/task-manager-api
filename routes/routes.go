package routes

import (
	"github.com/gin-gonic/gin"

	"task-manager-api/handlers"
	"task-manager-api/middleware"
	"task-manager-api/store"
)

// SetupRouter builds the Gin router with middleware and all routes.
// main.go and the tests both call this, so they use the same setup.
func SetupRouter() *gin.Engine {
	r := gin.New()                                    // empty router (no default middleware)
	r.Use(gin.Recovery(), middleware.RequestLogger()) // recover from panics + our logger

	taskStore := store.NewTaskStore()
	h := handlers.NewTaskHandler(taskStore)

	api := r.Group("/api/v1")
	{
		api.GET("/tasks", h.GetTasks)
		api.GET("/tasks/:id", h.GetTask)
		api.POST("/tasks", h.CreateTask)
		api.PUT("/tasks/:id", h.UpdateTask)
		api.DELETE("/tasks/:id", h.DeleteTask)
	}
	return r
}
