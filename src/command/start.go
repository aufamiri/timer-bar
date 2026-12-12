package command

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time-bar/src/dialogue"
	"time-bar/src/state"

	"github.com/spf13/cobra"
)

func start(_ *cobra.Command, args []string) error {
	var taskName, minuteString string

	if len(args) != 0 {
		if args[0] != "" {
			taskName = args[0]
		}

		if args[1] != "" {
			minuteString = args[1]
		}
	}

	if taskName == "" {
		userInput, err := dialogue.RenderDialogue(
			"Enter task name",
			"Task name (and minute to override, separated by comma)",
		)

		if err != nil {
			slog.Error("Failed to get user input from dialogue", slog.String("error", err.Error()))
			panic(err)
		}

		slog.Debug("Receive start user input from dialogue", slog.String("userInput", userInput))

		if userInput == "" {
			slog.Debug("Args and user input is empty, closing program")
			return nil
		}

		parsedTaskName, parsedMinuteString, err := parseUserInput(userInput)
		if err != nil {
			slog.Error("Failed to parse user input from dialogue", slog.String("error", err.Error()))
			panic(err)
		}

		slog.Debug("Parsed start user input from dialogue",
			slog.String("taskName", parsedTaskName),
			slog.String("minuteString", parsedMinuteString),
		)

		taskName = parsedTaskName
		minuteString = parsedMinuteString
	}

	slog.Debug("Start a new task", slog.String("taskName", taskName), slog.String("minutes", minuteString))
	var parsedDuration int

	if minuteString != "" {
		tempParsedDuration, err := strconv.Atoi(minuteString)
		if err != nil {
			slog.Error("Failed to parse task duration.", slog.String("duration", minuteString), slog.String("error", err.Error()))
			panic(err)
		}

		parsedDuration = tempParsedDuration
	}

	err := state.StartTask(state.FOCUS, taskName, parsedDuration)
	if err != nil {
		slog.Error("Failed to write task state.", slog.String("taskName", taskName), slog.String("duration", strconv.Itoa(parsedDuration)), slog.String("error", err.Error()))
		panic(err)
	}

	return nil
}

func parseUserInput(userInput string) (string, string, error) {
	if userInput == "" {
		return "", "", errors.New("user input is empty")
	}

	splitStrings := strings.Split(userInput, ",")
	splitStringsLength := len(splitStrings)

	if splitStringsLength == 0 {
		return "", "", errors.New("user input is empty")
	}

	if splitStringsLength == 1 {
		return strings.TrimSpace(splitStrings[0]), "", nil
	}

	return strings.TrimSpace(splitStrings[0]), strings.TrimSpace(splitStrings[1]), nil
}

var startCmd = &cobra.Command{
	Use:   "start [task] [minutes]",
	Short: "Start a focus session",
	Args:  cobra.MaximumNArgs(2),
	RunE:  start,
}

func init() {
	rootCmd.AddCommand(startCmd)
}
