package main

import (
	"fmt"
	"os"
)

func commandExit(c *config, arg string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config, arg string) error {
	fmt.Println("Welcome to the Pokedex!\nUsage: ")
	fmt.Println()
	for k, v := range c.Commands {
		fmt.Printf("%s: %s\n", k, v.description)
	}
	return nil
}

