package room

import (
	clients "MatchService/Internal/client"

	"github.com/gorilla/websocket"
)

type Room struct {
	Identifier string
	Clients    []*clients.Client
	BroadCast  chan []byte
}

func (r *Room) Run() {
	for message := range r.BroadCast {
		for _, client := range r.Clients {
			client.Connection.WriteMessage(websocket.TextMessage, message)
		}
	}
}

func (r *Room) AddClient(client *clients.Client) {
	r.Clients = append(r.Clients, client)
}

func (r *Room) IsClientAlreadyInRoom(new_client *clients.Client) bool {
	is_already_in_room := false

	for _, client := range r.Clients {
		if client != nil && client.Connection == new_client.Connection {
			is_already_in_room = true
			break
		}
	}
	return is_already_in_room
}

func (room *Room) Broadcast() {
	for message := range room.BroadCast {
		for _, client := range room.Clients {
			if client != nil {
				client.Connection.WriteMessage(websocket.TextMessage, message)
			}
		}
	}
}
