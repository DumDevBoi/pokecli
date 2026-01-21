package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	lower_text := strings.ToLower(text)
	return strings.Fields(lower_text)
}

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

// for help 
func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
}


func startRepl () {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		words := cleanInput((scanner.Text()))
		if len(words) == 0 {
			continue
		}
		command := words[0]
		
		commandType, exists := getCommands()[command]
		if exists {
			err := commandType.callback()
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Print("Unknown cmd")
			continue
		}
	}
}
















