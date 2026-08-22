package main

import (
	"time"

	pc "github.com/FooNameBar/pokedexcli/internal/pokecache"
)

func main() {
	start := "https://pokeapi.co/api/v2/location-area?limit=20&offset=0"
	c := config{
		Commands: map[string]cliCommand{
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
				description: "Displays the names of the next 20 location areas",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Displays the names of the previous 20 location areas",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore",
				description: "Displays the names of the pokemon in the given area",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Attempts to catch the given pokemon and add it the pokedex",
				callback:    commandCatch,
			},
		},
		Next:     &start,
		Previous: nil,
		Cache: pc.NewCache(time.Minute * 5),
	}
	startRepl(&c)
}
