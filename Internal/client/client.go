package clients

import "github.com/gorilla/websocket"

type Client struct {
	Id         int64
	Username   string
	Connection *websocket.Conn
}
