package handler

import (
	"errors"
	"github.com/gin-gonic/gin"
	"go-url-shortener/shortener"
	"go-url-shortener/store"
	"net/http"
)

type UrlCreationRequest struct {
	OriginalUrl string `json:"url" binding:"required"`
}

func CreateShortUrl(c *gin.Context) {
	var request UrlCreationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	short := shortener.GenerateShortLink(request.OriginalUrl)
	store.SaveUrl(short, request.OriginalUrl)

	host := c.Request.Host
	c.JSON(http.StatusOK, gin.H{
		"message":      "URL shortened successfully",
		"original_url": request.OriginalUrl,
		"short_url":    host + "/" + short,
	})
}

func RedirectUrl(c *gin.Context) {
	short := c.Param("shortUrl")
	originalUrl, err := store.GetUrl(short)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.Redirect(http.StatusFound, originalUrl)
}
