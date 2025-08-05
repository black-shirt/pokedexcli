package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/black-shirt/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	pokeapiClient pokeapi.Client
	nextLocationsURL *string
	previousLocationsURL *string
	pokedex map[string]pokeapi.Pokemon
}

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

		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <location_area>",
			description: "Lists the pokemon in a location area",
			callback:    commandExplore,
		},
		"catch": {
			name: "catch <pokemon_name",
			description: "Attempt to catch a pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect <pokemon_name",
			description: "View details about a caught pokemon",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "View all the pokemon in your pokedex",
			callback: commandPokedex,
		},
	}
}

/*
var commands = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
	"help": {
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
	},
}
*/

func startRepl(cfg *config) {
	reader := bufio.NewScanner(os.Stdin)

	commands := getCommands()

	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		command, exists := commands[commandName]

		if exists {
			err := command.callback(cfg, args...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

/*
func cleanInput(text string) []string {
        cleanText := []string{}
        text = strings.ToLower(text)
        text = strings.TrimSpace(text)
        j := 0
        for i, _ := range text {
                if unicode.IsSpace(rune(text[i])) {
                        cleanText = append(cleanText, text[j:i])
                        j = i + 1
                }
                if i == len(text) - 1 {
                        cleanText = append(cleanText, text[j:i])
                        break
                }
        }
        return cleanText
}
*/
