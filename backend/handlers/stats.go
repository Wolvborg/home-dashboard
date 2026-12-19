package handlers

import (
	"home-dashboard/internal/stats"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIError struct {
	Message string `json:"message"`
}
type Response struct {
	Data any       `json:"data"`
	Err  *APIError `json:"error"`
}

func ok(context *gin.Context, data any) {
	context.JSON(http.StatusOK, Response{Data: data, Err: nil})
}

func fail(context *gin.Context, status int, message string) {
	context.JSON(status, Response{Data: nil, Err: &APIError{Message: message}})
}

func RegisterStatsHandler(rg *gin.RouterGroup) {
	rg.GET("processor", process)
	rg.GET("memory", memory)
	rg.GET("disk", disk)
	rg.GET("network", network)
}

func memory(c *gin.Context) {
	m, err := stats.GetMemory()

	if err != nil {
		log.Println("memory stats:", err)
		fail(c, http.StatusInternalServerError, "Could Not Read Memory")
		return
	}

	ok(c, m)
}

func process(c *gin.Context) {
	m, err := stats.GetProcess()

	if err != nil {
		log.Println("memory stats:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read memory"})
		return
	}

	c.JSON(http.StatusOK, m)
}

func disk(c *gin.Context) {
	m, err := stats.GetDisk()

	if err != nil {
		log.Println("memory stats:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read memory"})
		return
	}

	c.JSON(http.StatusOK, m)
}

func network(c *gin.Context) {
	m, err := stats.GetNetwork()

	if err != nil {
		log.Println("memory stats:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read memory"})
		return
	}

	c.JSON(http.StatusOK, m)
}
