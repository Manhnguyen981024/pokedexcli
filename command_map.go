package main

import (
	"fmt"

	"github.com/Manhnguyen981024/pokedexcli/internal/httpclient"
)

func commandMapNext(conf *config, args ...string) error {
	value, err := conf.pokeapiClient.GetLocations(conf.nextLocationsURL)
	if err != nil {
		return err
	}
	conf.nextLocationsURL = value.Next
	conf.prevLocationsURL = value.Previous
	printLocations(value)
	return nil
}

func commandMapBack(conf *config, args ...string) error {
	value, err := conf.pokeapiClient.GetLocations(conf.prevLocationsURL)
	if err != nil {
		return err
	}
	conf.nextLocationsURL = value.Next
	conf.prevLocationsURL = value.Previous
	printLocations(value)
	return nil
}

func printLocations(locations httpclient.PokedexResp) {
	for _, v := range locations.Results {
		fmt.Println(v.Name)
	}
}
