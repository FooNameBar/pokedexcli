package main

import (
	"fmt"
	"strings"
)

func commandPokedex(c *config, arg string) error {
	var pokemon strings.Builder
	pokemon.WriteString("Your Pokedex:\n")
	for p := range c.Pokedex {
		pokemon.WriteString("  - ")
		pokemon.WriteString(p)
		pokemon.WriteString("\n")
	}
	fmt.Print(pokemon.String())
	return nil
}
