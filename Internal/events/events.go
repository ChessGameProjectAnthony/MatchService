package events

var Events = map[string]string{
	"Join":        "join",
	"SendMessage": "send-message",
	"GetMyInfo":   "get-my-info",
}

type IncomingEvent struct {
	Event string `json:"event"`
	Room  string `json:"room"`
	Data  string `json:"data"`
}
