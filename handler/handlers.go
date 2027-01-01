package handler

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/samuelfreitasdev/go-url-shortener/shortener"
	"github.com/samuelfreitasdev/go-url-shortener/store"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// Store keeps the URL behind each short code.
type Store interface {
	// SaveUrl returns store.ErrCodeTaken when the code holds another URL.
	SaveUrl(code, original string) error
	// GetUrl returns store.ErrNotFound when the code does not exist.
	GetUrl(code string) (string, error)
	Ping(ctx context.Context) error
}

// Handler serves the HTTP routes on top of a Store.
type Handler struct {
	Store Store
}

type UrlCreationRequest struct {
	OriginalUrl string `json:"url" binding:"required,max=2048"`
}

func isWebUrl(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

// shortUrl builds the public address of a code. BASE_URL wins over the request,
// which is needed behind a proxy that terminates TLS.
func shortUrl(r *http.Request, code string) string {
	base := strings.TrimRight(os.Getenv("BASE_URL"), "/")
	if base == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		base = scheme + "://" + r.Host
	}
	return base + "/" + code
}

// maxBodyBytes leaves room for the longest accepted URL, even with JSON escapes.
const maxBodyBytes = 16 << 10

// saveUrl stores the URL and returns its code, deriving another one while the code is taken.
func (h Handler) saveUrl(original string) (code string, err error) {
	seed := original
	for range 5 {
		code = shortener.GenerateShortLink(seed)
		if err = h.Store.SaveUrl(code, original); !errors.Is(err, store.ErrCodeTaken) {
			break
		}
		seed += "#"
	}
	return code, err
}

func (h Handler) CreateShortUrl(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	var request UrlCreationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		status := http.StatusBadRequest
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
			status = http.StatusRequestEntityTooLarge
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	if !isWebUrl(request.OriginalUrl) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url must be an absolute http or https URL"})
		return
	}

	short, err := h.saveUrl(request.OriginalUrl)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "URL shortened successfully",
		"original_url": request.OriginalUrl,
		"short_url":    shortUrl(c.Request, short),
	})
}

func (h Handler) RedirectUrl(c *gin.Context) {
	short := c.Param("shortUrl")
	originalUrl, err := h.Store.GetUrl(short)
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
