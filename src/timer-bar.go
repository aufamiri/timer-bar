package main

import (
	"fmt"
	"os"
	"time-bar/src/command"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: timer-bar <command> <args>")
		return
	}

	switch os.Args[1] {
	case "start":
		command.Start()
		break
	}
}
