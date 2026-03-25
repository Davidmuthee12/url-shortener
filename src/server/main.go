package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"url-shortener/pkg/api"
)

func main() {
	api.InitURLStore()

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://127.0.0.1:5500", "http://localhost:5500", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		AllowCredentials: true,
	}))

	r.POST("/shorten", api.ShortenURL)
	r.GET("/:shorturl", api.RedirectURL)

	r.Run(":8080")
}