package api

import (
	"fmt"
	"net/http"
	"github.com/gin-gonic/gin"
	"url-shortener/handlers"
	"os"
	"encoding/json"
)



var urlStore = make(map[string]string)
const urlStoreFile = "urls.json"

func loadURLStore() {
	file, err := os.Open(urlStoreFile)
	if err != nil {
		if os.IsNotExist(err) {
			urlStore = make(map[string]string)
			return
		}
		fmt.Println("Error opening urlStore file:", err)
		return
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&urlStore)
	if err != nil {
		fmt.Println("Error decoding urlStore file:", err)
		urlStore = make(map[string]string)
	}
}

func saveURLStore() {
	file, err := os.Create(urlStoreFile)
	if err != nil {
		fmt.Println("Error saving urlStore:", err)
		return
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.Encode(urlStore)
}

// Generate a unique short code that does not exist in urlStore
func generateUniqueShortURL() string {
	for {
		code := handlers.GenerateShortURL()
		if _, exists := urlStore[code]; !exists {
			return code
		}
	}
}

func ShortenURL(c *gin.Context) {
	var req struct {
		OriginalURL string `json:"original_url"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Request"})
		return
	}

		shortCode := generateUniqueShortURL()
		urlStore[shortCode] = req.OriginalURL
		saveURLStore()
		fmt.Println("Generated short code:", shortCode)
		c.JSON(http.StatusOK, gin.H{
			"short_code": shortCode,
			"short_url":  "http://localhost:8080/" + shortCode,
		})
}


func RedirectURL(c *gin.Context){ 
	shortCode := c.Param("shorturl")
	originalURL, exists := urlStore[shortCode]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL Not Found"})
		return
	}
	fmt.Println("Looking for:", shortCode)
	fmt.Println("Current store:", urlStore)
	c.Redirect(http.StatusFound, originalURL)
}

func InitURLStore() {
	loadURLStore()
}