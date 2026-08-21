package main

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
		},
		Next:     &start,
		Previous: nil,
	}
	startRepl(&c)
}
