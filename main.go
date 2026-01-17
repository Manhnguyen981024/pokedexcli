package main

import (
	"time"

	"github.com/Manhnguyen981024/pokedexcli/internal/httpclient"
)

func main() {
	pokeClient := httpclient.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		pokeapiClient: pokeClient,
		pokeDex: map[string]httpclient.PokemonInfo{},
	}
	startRepl(cfg)
}
