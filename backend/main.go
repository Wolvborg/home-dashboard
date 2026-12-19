package main

import (
	"home-dashboard/handlers"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	api := router.Group("/api")
	api.GET("/health", health)

	handlers.RegisterStatsHandler(api.Group("/stats"))

	if err := router.Run(":5000"); err != nil {
		log.Fatal(err)
	}
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
