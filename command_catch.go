package main

import (
	"errors"
	"fmt"
	"math/rand"

)

// var Pokedex = map[string]httpclient.PokemonInfo{}

func commandCatch(conf *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	pokeName := args[0]
	pokemon, err := conf.pokeapiClient.GetPokemonInfo(pokeName)
	if err != nil {
		return err
	}
	baseExp := pokemon.BaseExperience
	userExp := rand.Intn(baseExp)
	chance := float64(userExp) / float64(baseExp)
	fmt.Printf("Throwing a Pokeball at %s...\n", pokeName)
	if rand.Float64() < chance {
		if _, ok := conf.pokeDex[pokeName]; !ok {
			conf.pokeDex[pokeName] = pokemon
			fmt.Printf("%s escaped!...\n", pokeName)

		} else {
			fmt.Printf("%s was caught!\n", pokeName)
		}
	} else {
		fmt.Printf("%s not escaped!...\n", pokeName)
	}

	return nil
}
