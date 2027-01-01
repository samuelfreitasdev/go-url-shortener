package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Health answers 200 when Redis is reachable and 503 otherwise.
func (h Handler) Health(c *gin.Context) {
	if err := h.Store.Ping(c.Request.Context()); err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
