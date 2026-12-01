package messagehandling

import (
	models "StreamTTS/Models"

	"log/slog"
)

func CreatePrintHandler() *Handler {
	return &Handler {
		Condition: func(am models.APIChatMessage) bool { return true },
		Action: printAction,
		Filtered: true,
	}
}

func printAction(msg models.APIChatMessage) {
	var name = msg.Payload.Event.Broadcaster_User_Name
	var message = msg.Payload.Event.Message.Text

	slog.Info(name, slog.String("MSG", message))
}
