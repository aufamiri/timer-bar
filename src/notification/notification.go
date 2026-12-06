package notification

import (
	"log/slog"

	"github.com/gen2brain/beeep"
)

const AppName = "Timer-Bar"

func SendNotification(title string, body string) {
	slog.Debug("Sending notification", slog.String("title", title), slog.String("body", body))

	beeep.AppName = AppName
	err := beeep.Alert(title, body, nil)
	if err != nil {
		slog.Error("Notification failed: ", slog.String("error", err.Error()))
	}
}
