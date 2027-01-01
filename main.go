package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/samuelfreitasdev/go-url-shortener/handler"
	"github.com/samuelfreitasdev/go-url-shortener/store"
)

func listenAddr() string {
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	return ":9808"
}

func main() {
	fmt.Println("Hello Go URL Shortener !🚀")

	storeService := store.InitializeStore()
	defer func() { _ = storeService.Close() }()
	h := handler.Handler{Store: storeService}

	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hey URL Shortener !",
		})
	})

	r.GET("/health", h.Health)
	r.POST("/", h.CreateShortUrl)
	r.GET("/:shortUrl", h.RedirectUrl)

	listener, err := net.Listen("tcp", listenAddr())
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	fmt.Println("Listening on", listener.Addr())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := serve(ctx, listener, r); err != nil {
		fmt.Println("Error running server:", err)
	}
}
