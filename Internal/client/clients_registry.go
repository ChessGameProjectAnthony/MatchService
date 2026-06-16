package clients

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Clients_Registry struct {
	Mutex   sync.Mutex
	Clients map[*websocket.Conn]*Client
}

var ClientsRegistry = &Clients_Registry{
	Mutex:   sync.Mutex{},
	Clients: make(map[*websocket.Conn]*Client),
}

func (cr *Clients_Registry) AddUser(client Client) {
	ClientsRegistry.Mutex.Lock()
	ClientsRegistry.Clients[client.Connection] = &client
	ClientsRegistry.Mutex.Unlock()
}

func (cr *Clients_Registry) RemoveUser(client Client) {
	ClientsRegistry.Mutex.Lock()
	delete(ClientsRegistry.Clients, client.Connection)
	ClientsRegistry.Mutex.Unlock()
}
