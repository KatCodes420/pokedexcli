package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/katcodes420/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args ...string) error
}

type config struct {
	nextURL     string
	previousURL string
	cache       *pokecache.Cache
	pokedex     map[string]Pokemon
}

type Pokemon struct {
	Name string
}

var commands map[string]cliCommand
var globalConfig *config

func initCommands() {
	commands = map[string]cliCommand{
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
		"map": {
			name:        "map",
			description: "Show next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show previous 20 locations",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List caught pokemon",
			callback:    commandPokedex,
		},
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	globalConfig = &config{
		nextURL:     "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
		previousURL: "",
		cache:       pokecache.NewCache(10 * time.Second),
		pokedex:     make(map[string]Pokemon),
	}

	initCommands()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			continue
		}

		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		cmdName := input[0]
		args := input[1:]

		cmd, ok := commands[cmdName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := cmd.callback(globalConfig, args...); err != nil {
			fmt.Println(err)
		}
	}
}

func commandExit(cfg *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for _, cmd := range commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}