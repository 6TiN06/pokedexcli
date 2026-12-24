package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display a help message",
			callback:    commandHelp,
		},
	}
}

func cleanInput(text string) []string {
	var splits []string

	splits = strings.Fields(text)
	for idx, str := range splits {
		splits[idx] = strings.ToLower(str)
	}

	return splits
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "reading Stdin", err)
		}
		line := scanner.Text()

		if cmd, ok := getCommands()[line]; !ok {
			fmt.Print("Unkown command")
		} else {
			if err := cmd.callback(); err != nil {
				fmt.Errorf("Command error: %v", err)
			}
		}

	}

}
