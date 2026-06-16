package main

import (
	"MatchService/Internal/events"
	websockethandlers "MatchService/Internal/websocket_handlers"
	"fmt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

const port string = "6060"

func main() {
	fmt.Println("Initializing...")
	server := gin.Default()

	server.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"*"},
		AllowHeaders:     []string{"*"},
		AllowCredentials: true,
		AllowWebSockets:  true,
	}))

	fmt.Println("Registering events...")
	router := events.RegisterEvents()
	fmt.Println("Events registered...")

	server.GET("/ws", func(ctx *gin.Context) {
		go websockethandlers.SocketHandler(ctx, router)
	})

	server.Run(":" + port)
	fmt.Println("Server started at :" + port + "...")
}
