package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"promanag/internal/handlers"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB) {
	userHandler := handlers.NewUserHandler(db)
	taskHandler := handlers.NewTaskHandler(db)
	projectHandler := handlers.NewProjectHandler(db)

	// User routes
	users := r.Group("/users")
	{
		users.GET("", userHandler.GetAllUsers)
		users.POST("", userHandler.CreateUser)
		users.GET("/:id", userHandler.GetUserByID)
		users.PUT("/:id", userHandler.UpdateUser)
		users.DELETE("/:id", userHandler.DeleteUser)
		users.GET("/:id/tasks", userHandler.GetUserTasks)
		users.GET("/search", userHandler.SearchUser)
	}

	// Task routes
	tasks := r.Group("/tasks")
	{
		tasks.GET("", taskHandler.GetAllTasks)
		tasks.POST("", taskHandler.CreateTask)
		tasks.GET("/:id", taskHandler.GetTaskByID)
		tasks.PUT("/:id", taskHandler.UpdateTask)
		tasks.DELETE("/:id", taskHandler.DeleteTask)
		tasks.GET("/search", taskHandler.SearchTasks)
	}

	// Project routes
	projects := r.Group("/projects")
	{
		projects.GET("", projectHandler.GetAllProjects)
		projects.POST("", projectHandler.CreateProject)
		projects.GET("/:id", projectHandler.GetProjectByID)
		projects.PUT("/:id", projectHandler.UpdateProject)
		projects.DELETE("/:id", projectHandler.DeleteProject)
		projects.GET("/:id/tasks", projectHandler.GetProjectTasks)
		projects.GET("/search", projectHandler.SearchProjects)
	}
}
