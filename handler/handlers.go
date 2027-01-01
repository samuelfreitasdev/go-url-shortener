package handler

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/samuelfreitasdev/go-url-shortener/shortener"
	"github.com/samuelfreitasdev/go-url-shortener/store"
	"net/http"
	"net/url"
	"os"
	"strings"
)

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
func saveUrl(original string) (code string, err error) {
	seed := original
	for range 5 {
		code = shortener.GenerateShortLink(seed)
		if err = store.SaveUrl(code, original); !errors.Is(err, store.ErrCodeTaken) {
			break
		}
		seed += "#"
	}
	return code, err
}

func CreateShortUrl(c *gin.Context) {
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

	short, err := saveUrl(request.OriginalUrl)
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
