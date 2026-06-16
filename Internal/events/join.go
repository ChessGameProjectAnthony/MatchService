package events

import (
	clients "MatchService/Internal/client"
	"MatchService/Internal/room"

	"github.com/gorilla/websocket"
)

func Join(client clients.Client, data IncomingEvent) {
	room_name := data.Room
	room_data := room.RoomsRegistry.Rooms[room_name]

	if room_data == nil {
		room_data = room.RoomsRegistry.AddRoom(data.Room, &client)
		room_data.Run()
		return
	}

	if room_data.IsClientAlreadyInRoom(&client) {
		client.Connection.WriteMessage(websocket.TextMessage, []byte("Already joined "+data.Room))
		return
	}
	room_data.AddClient(&client)
}
