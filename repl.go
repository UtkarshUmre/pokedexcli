package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl(cfg *config) {

	scanner := bufio.NewScanner(os.Stdin)

	for {

		fmt.Print("> ")

		scanner.Scan()
		text := scanner.Text()

		cleanedOutput := cleanInput(text)
		if len(cleanedOutput) == 0 {
			continue
		}

		commandName := cleanedOutput[0]

		availableCommands := getCommands()

		command, ok := availableCommands[commandName]
		if !ok {
			fmt.Println("invalid command")
			continue
		}
		err := command.callback(cfg)
		if err != nil {
			fmt.Println(err)
		}

	}

}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "prints the help menu",
			callback:    callbackHelp,
		},

		"map": {
			name:        "map",
			description: "Lists some location areas",
			callback:    callbackMap,
		},

		"mapb": {
			name:        "mapb",
			description: "Lists previous location areas",
			callback:    callbackMapb,
		},

		"exit": {
			name:        "exit",
			description: "turns off the pokedex application",
			callback:    callbackExit,
		},
	}
}

func cleanInput(str string) []string {

	lowered := strings.ToLower(str)
	words := strings.Fields(lowered)
	return words
}
