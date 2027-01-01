package handler

import (
	"context"

	"github.com/samuelfreitasdev/go-url-shortener/store"
)

// memoryStore is the in-memory Store of the handler tests.
type memoryStore map[string]string

func (m memoryStore) SaveUrl(code, original string) error {
	if current, ok := m[code]; ok && current != original {
		return store.ErrCodeTaken
	}
	m[code] = original
	return nil
}

func (m memoryStore) GetUrl(code string) (string, error) {
	if original, ok := m[code]; ok {
		return original, nil
	}
	return "", store.ErrNotFound
}

func (memoryStore) Ping(context.Context) error { return nil }
