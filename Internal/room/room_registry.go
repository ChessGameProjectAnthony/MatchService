package room

import (
	clients "MatchService/Internal/client"
	"sync"
)

type Room_Registry struct {
	Mutex sync.Mutex
	Rooms map[string]*Room
}

var RoomsRegistry = &Room_Registry{
	Mutex: sync.Mutex{},
	Rooms: make(map[string]*Room),
}

func (rr *Room_Registry) AddRoom(identifier string, client *clients.Client) *Room {
	newRoom := &Room{
		Identifier: identifier,
		Clients:    []*clients.Client{client},
		BroadCast:  make(chan []byte),
	}
	RoomsRegistry.Rooms[identifier] = newRoom
	return newRoom
}
