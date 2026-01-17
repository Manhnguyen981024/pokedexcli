package main

import (
	"errors"
	"fmt"
)

func commandInspect(conf *config, args ...string) error {
	if len(args) != 1{
		return errors.New("You must fill a pokemon name!")
	}
	poke, ok := conf.pokeDex[args[0]]
	if !ok {
		return errors.New("You don't have any pokemon") 
	}

	fmt.Printf("Name: %s\n", args[0])
	fmt.Printf("Height: %d\n", poke.Height)
	fmt.Printf("Weight: %d\n", poke.Weight)
	fmt.Println("Stats:")
	for _, v := range poke.Stats{
		fmt.Printf("-%s: %d\n", v.Stat.Name, v.BaseStat)
	}
	fmt.Println("Types:")
	for _, v := range poke.Types{
		fmt.Printf("- %s\n", v.Type.Name)
	}
	return nil
}
