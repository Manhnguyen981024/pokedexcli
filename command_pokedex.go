package main

import "fmt"

func commandPokedex(conf *config, args ...string) error {
	if len(conf.pokeDex) == 0 {
		return fmt.Errorf("You don't have any pokemon!!")
	}
	fmt.Println("Your Pokedex:")
	for k := range conf.pokeDex {
		fmt.Printf("- %s\n", k)
	}
	return nil
}
