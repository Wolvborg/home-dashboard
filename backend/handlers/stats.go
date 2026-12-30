package handlers

import (
	"home-dashboard/internal/stats"
	"log"
	"net/http"
	"time"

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
	// rg.GET("processes", process)
	// rg.GET("memory", memory)
	rg.GET("disk", disk)
	// rg.GET("net", network)
	rg.GET("stream", StreamStats)
}

func StreamStats(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	ctx := c.Request.Context()

	for {
		select {
		case <-ctx.Done(): // browser closed the tab or connection
			return
		case <-ticker.C: // every 2 seconds
			m, err := stats.GetMemory()
			if err != nil {
				c.SSEvent("error", gin.H{"message": "could not read memory"})
			} else {
				c.SSEvent("memory", m)
			}

			p, err := stats.GetProcesses()
			if err != nil {
				c.SSEvent("error", gin.H{"message": "could not read process"})
			} else {
				c.SSEvent("process", p)
			}

			n, err := stats.GetNetwork()
			if err != nil {
				c.SSEvent("error", gin.H{"message": "could not read network"})
			} else {
				c.SSEvent("network", n)
			}

			c.Writer.Flush()
		}
	}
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
	p, err := stats.GetProcesses()

	if err != nil {
		log.Println("memory stats:", err)
		fail(c, http.StatusInternalServerError, "could not read Process")
		return
	}

	ok(c, p)
}

func disk(c *gin.Context) {
	d, err := stats.GetDisk()

	if err != nil {
		log.Println("disk stats:", err)
		fail(c, http.StatusInternalServerError, "Could Not Read Disk")
		return
	}

	ok(c, d)
}

func network(c *gin.Context) {
	n, err := stats.GetNetwork()

	if err != nil {
		log.Println("memory stats:", err)
		fail(c, http.StatusInternalServerError, "could not read Network")
		return
	}

	ok(c, n)
}
