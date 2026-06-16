package events

import (
	clients "MatchService/Internal/client"
	"strings"

	"github.com/gorilla/websocket"
)

var colors = map[string]string{
	"Reset":  "\033[0m",
	"Red":    "\033[31m",
	"Green":  "\033[32m",
	"Yellow": "\033[33m",
	"Blue":   "\033[34m",
	"Purple": "\033[35m",
	"Cyan":   "\033[36m",
	"White":  "\033[37m",
}

func GetMyInfo(client clients.Client, data IncomingEvent) {
	// val := reflect.ValueOf(client)

	// ty := val.Type()
	// var sb strings.Builder
	// sb.WriteString("Your data:\n")
	// for i := range val.NumField() {
	// 	field_name := ty.Field(i).Name
	// 	field_val := fmt.Sprintf("%v", val.Field(i).Interface())
	// 	sb.WriteString(string(field_name) + ":\t" + string(field_val) + "\n")
	// }
	// client.Connection.WriteMessage(websocket.TextMessage, []byte(sb.String()))

	var sb strings.Builder
	sb.WriteString("Your data:\n")
	sb.WriteString("Username:\t\t" + client.Username + "\n")
	sb.WriteString("Connection:\t\t" + client.Connection.RemoteAddr().String() + "\n")
	sb.WriteString("Id:\t\t" + string(client.Id) + "\n")
	client.Connection.WriteMessage(websocket.TextMessage, []byte(sb.String()))
}
