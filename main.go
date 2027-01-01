package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/samuelfreitasdev/go-url-shortener/handler"
	"github.com/samuelfreitasdev/go-url-shortener/store"
	"os"
)

func listenAddr() string {
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	return ":9808"
}

func main() {
	fmt.Printf("Hello Go URL Shortener !🚀")

	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hey URL Shortener !",
		})
	})

	r.POST("/", handler.CreateShortUrl)
	r.GET("/:shortUrl", handler.RedirectUrl)

	store.InitializeStore()

	err := r.Run(listenAddr())
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
}
