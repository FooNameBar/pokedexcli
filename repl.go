package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	api "github.com/FooNameBar/pokedexcli/internal/pokeapi"
	pc "github.com/FooNameBar/pokedexcli/internal/pokecache"
)

func startRepl(c *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			text := scanner.Text()
			cleaned := cleanInput(text)

			command, ok := c.Commands[cleaned[0]]
			if ok {
				arg := ""
				if command.name == "explore" || command.name == "catch" || command.name == "inspect" {
					if len(cleaned) == 1 {
						fmt.Printf("Need to specify area with command '%s'\n", command.name)
						continue
					}
					arg = cleaned[1]
				}

				err := command.callback(c, arg)
				if err != nil {
					fmt.Printf("%v", err)
					continue
				}
			} else {
				fmt.Println("Unknown command")
				continue
			}

		}
	}

}

func cleanInput(text string) []string {
	// fmt.Printf("\n\nStarting Input: %s\n", text)
	trimmed := strings.TrimSpace(text)

	sections := make([]string, 0)
	wordStart := 0
	for i, rn := range trimmed {
		if rn != ' ' && rn != '\t' && rn != '\n' {
			continue
		}
		sections = append(sections, trimmed[wordStart:i])
		wordStart = i + 1
	}
	sections = append(sections, trimmed[wordStart:])

	words := make([]string, 0)
	for _, s := range sections {
		// fmt.Printf("Section: %s\n", s)

		if s == "" {
			continue
		}
		lowered := strings.ToLower(s)
		trimmed := strings.ToLower(lowered)
		if strings.ContainsAny(trimmed, " \t\n") {
			// fmt.Printf("%s contains whitespace, skipping\n", trimmed)
			continue
		}

		words = append(words, lowered)
	}
	return words
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

type config struct {
	Commands map[string]cliCommand
	Next     *string
	Previous *string
	Cache    *pc.Cache
	Args     []string
	Pokedex  map[string]api.Pokemon
}
