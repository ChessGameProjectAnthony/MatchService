package events

import (
	clients "MatchService/Internal/client"
	"MatchService/Internal/room"
	"fmt"

	"github.com/gorilla/websocket"
)

func SendMessage(client clients.Client, data IncomingEvent) {
	if len(data.Room) < 1 {
		return
	}
	var room = room.RoomsRegistry.Rooms[data.Room]
	if room == nil {
		client.Connection.WriteMessage(websocket.TextMessage, []byte("room "+data.Room+" was not found"))
		return
	}
	room.BroadCast <- []byte(data.Data)
	fmt.Println("Enviando para " + data.Room)
}
