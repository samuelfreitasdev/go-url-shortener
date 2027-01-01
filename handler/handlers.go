package handler

import (
	"errors"
	"github.com/gin-gonic/gin"
	"go-url-shortener/shortener"
	"go-url-shortener/store"
	"net/http"
	"net/url"
)

type UrlCreationRequest struct {
	OriginalUrl string `json:"url" binding:"required"`
}

func isWebUrl(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

func CreateShortUrl(c *gin.Context) {
	var request UrlCreationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !isWebUrl(request.OriginalUrl) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url must be an absolute http or https URL"})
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
