package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/samuelfreitasdev/go-url-shortener/store"
)

// Health answers 200 when Redis is reachable and 503 otherwise.
func Health(c *gin.Context) {
	if err := store.Ping(c.Request.Context()); err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
