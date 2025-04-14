package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go-url-shortener/handler"
	"go-url-shortener/store"
)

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

	err := r.Run(":9808")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
}
