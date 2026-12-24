package main

import "fmt"

func commandHelp() error {
	fmt.Print("\nWelcome to the Pokedex!\n")
	fmt.Print("Usage: \n")

	for cmd, details := range getCommands() {
		fmt.Print(cmd + " : " + details.description + "\n")
	}

	return nil
}
