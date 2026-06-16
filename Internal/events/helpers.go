package events

import (
	clients "MatchService/Internal/client"

	"github.com/gorilla/websocket"
)

type EventHandler func(client clients.Client, data IncomingEvent)

type EventRouter struct {
	handlers map[string]EventHandler
}

func NewEventRouter() *EventRouter {
	return &EventRouter{handlers: make(map[string]EventHandler)}
}

func (er *EventRouter) On(event string, handler EventHandler) {
	er.handlers[event] = handler
}

func (er *EventRouter) Handle(client clients.Client, event string, data IncomingEvent) {
	if handler, ok := er.handlers[event]; ok {
		handler(client, data)
	} else {
		client.Connection.WriteMessage(websocket.TextMessage, []byte("Unknown event: "+event))
	}
}

func RegisterEvents() EventRouter {
	router := NewEventRouter()
	router.On(Events["Join"], Join)
	router.On(Events["SendMessage"], SendMessage)
	router.On(Events["GetMyInfo"], GetMyInfo)
	return *router
}
