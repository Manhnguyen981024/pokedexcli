package main

import (
	"errors"
	"fmt"

	"github.com/Manhnguyen981024/pokedexcli/internal/httpclient"
)

func commandExplore(conf *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	pokemon, err := conf.pokeapiClient.GetPokemons(args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", args[0])
	printPokemonList(pokemon)
	return nil
}

func printPokemonList(pokemon httpclient.Pokemon) {
	for _, poke := range pokemon.PokemonEncounters {
		fmt.Printf("- %s \n", poke.Pokemon.Name)

	}
}
