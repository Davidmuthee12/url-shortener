package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"log"
)

func GenerateShortURL() string {
	b := make([]byte, 6)

	_, err := rand.Read(b)
	if err != nil {
		log.Fatal("Failed to generate random bytes:", err)
	}

	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(b)
}