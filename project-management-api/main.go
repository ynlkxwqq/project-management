package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	db := initDB()

	// Create Gin router
	r := gin.Default()

	// POST /users
	r.POST("/users", func(c *gin.Context) {
		var user User
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, user)
	})

	// Start server
	log.Println("Server running on :8080")
	r.Run(":8080")
}
