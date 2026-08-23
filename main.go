package main

import (
	"time"

	api "github.com/FooNameBar/pokedexcli/internal/pokeapi"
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
			"inspect": {
				name:        "inspect",
				description: "View the stats of a pokemon in the pokedex (must have been caught)",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "View all the pokemon you've caught",
				callback:    commandPokedex,
			},
		},
		Next:     &start,
		Previous: nil,
		Cache: pc.NewCache(time.Minute * 5),
		Pokedex: make(map[string]api.Pokemon),
	}
	startRepl(&c)
}
