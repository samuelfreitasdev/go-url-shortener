package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type unreachableStore struct{ memoryStore }

func (unreachableStore) Ping(context.Context) error { return errors.New("unreachable") }

func TestHealth(t *testing.T) {
	for status, store := range map[int]Store{
		http.StatusServiceUnavailable: unreachableStore{},
		http.StatusOK:                 memoryStore{},
	} {
		r := gin.New()
		r.GET("/health", Handler{Store: store}.Health)

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
		assert.Equal(t, status, w.Code)
	}
}
