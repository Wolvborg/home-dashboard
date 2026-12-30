package main

import (
	"home-dashboard/handlers"
	"home-dashboard/internal"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	api := router.Group("/api")
	api.GET("/health", internal.Gethealth)

	handlers.RegisterStatsHandler(api.Group("/stats"))

	if err := router.Run(":5000"); err != nil {
		log.Fatal(err)
	}
}
