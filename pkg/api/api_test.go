
package api

import (
	"testing"
	"url-shortener/handlers"
)

func TestGenerateShortURL(t *testing.T) {
	code := handlers.GenerateShortURL()
	if len(code) == 0 {
		t.Error("Expected non-empty short URL code")
	}
}
