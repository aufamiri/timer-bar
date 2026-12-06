package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time-bar/src/command"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: timer-bar <command> <args>")
		return
	}

	verbose := flag.Bool("v", false, "enable verbose logging")
	flag.Parse()

	var logLevel slog.LevelVar
	if *verbose {
		logLevel.Set(slog.LevelDebug)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: &logLevel,
	}))
	slog.SetDefault(logger)

	slog.Debug("Starting timer-bar")

	switch os.Args[1] {
	case "start":
		command.Start()
		break
	case "tick":
		command.Tick()
		break
	}
}
