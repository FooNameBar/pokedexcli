package main

import "fmt"

func commandInspect(c *config, arg string) error{
	pokemon, exists := c.Pokedex[arg]
	if !exists {
		return fmt.Errorf("you have not caught that pokemon\n")
	}

	fmt.Print(pokemon.String())
	return nil
}
