package main

import "fmt"

func commandHelp(cfg *config, option string) error {
	fmt.Print("Welcome to the Pokedex!\n")
	fmt.Print("Usage: \n")

	for cmd, details := range cfg.commands {
		fmt.Print(cmd + " : " + details.description + "\n")
	}

	return nil
}
