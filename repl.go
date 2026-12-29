package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/6TiN06/pokedexcli/internal/pokecache"
)

type config struct {
	commands    map[string]cliCommand
	cache 	    pokecache.Cache
	nextUrl     string
	previousUrl string
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config) error
}

func cleanInput(text string) []string {
	var splits []string

	splits = strings.Fields(text)
	for idx, str := range splits {
		splits[idx] = strings.ToLower(str)
	}

	return splits
}

func startRepl(cfg *config) error {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "reading Stdin", err)
		}
		line := scanner.Text()

		if cmd, ok := cfg.commands[line]; !ok {
			fmt.Print("Unkown command\n")
		} else {
			if err := cmd.callback(cfg); err != nil {
				return fmt.Errorf("Command error: %v", err)
			}
		}
	}
}
