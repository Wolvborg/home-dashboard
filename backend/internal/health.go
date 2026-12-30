package internal

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Gethealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
