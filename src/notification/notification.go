package notification

import (
	"log/slog"

	"github.com/gen2brain/beeep"
)

func SendNotification(taskName string) {
	slog.Debug("Sending notification", slog.String("taskName", taskName))

	err := beeep.Alert("Time's up!", "Finished: "+taskName, "")
	if err != nil {
		slog.Error("Notification failed: ", slog.String("error", err.Error()))
	}
}
