package main

import (
	"fmt"
	"os"
)

type commandLineArg string

const (
	start   commandLineArg = "start"
	stop    commandLineArg = "stop"
	spend   commandLineArg = "spend"
	routine commandLineArg = "routine"
	lunch   commandLineArg = "lunch"
	status  commandLineArg = "status"
	help    commandLineArg = "help"
)

const usage = `Usage: overtimer [command]

  status   Show overtime or debt (default)
  routine  Record the start or end of the workday
  lunch    Start or finish a lunch break
  start    Start tracking overtime
  spend    Start spending overtime
  stop     Stop the current activity
  help     Show this help (-h, --help)`

func readCommand() (commandLineArg, error) {
	return parseArguments(os.Args[1:])
}

func parseArguments(args []string) (commandLineArg, error) {
	if len(args) > 1 {
		return status, fmt.Errorf("only one parameter can be specified")
	} else if len(args) == 0 {
		return status, nil
	}

	command := commandLineArg(args[0])
	switch command {
	case start, stop, spend, routine, lunch, status:
		return command, nil
	case help, "-h", "--help":
		return help, nil
	case "":
		return status, nil
	default:
		return status, fmt.Errorf("unknown command provided") //enforce commands explicitly added here or error
	}
}
