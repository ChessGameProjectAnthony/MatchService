package websockethandlers

import (
	clients "MatchService/Internal/client"
	"MatchService/Internal/events"
	"encoding/json"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func SocketHandler(ctx *gin.Context, router events.EventRouter) {
	connection, err := Upgrader.Upgrade(ctx.Writer, ctx.Request, nil)

	if err != nil {
		fmt.Println("Error ocurred at connection upgrade: ", err)
		return
	}
	defer connection.Close()
	user := clients.Client{
		Connection: connection,
	}

	clients.ClientsRegistry.AddUser(user)

	for {
		_, message, err := connection.ReadMessage()
		if err != nil {
			clients.ClientsRegistry.RemoveUser(clients.Client{
				Connection: connection,
			})
			break
		}

		JsonMessage := events.IncomingEvent{}

		parseErr := json.Unmarshal(message, &JsonMessage)
		if parseErr != nil {
			fmt.Println("An Error occured at parsing message", parseErr)
			user.Connection.WriteMessage(
				websocket.TextMessage,
				[]byte("Sent message is invalid, it will not be fowarded"))
		}

		go router.Handle(user, JsonMessage.Event, JsonMessage)
	}
}
