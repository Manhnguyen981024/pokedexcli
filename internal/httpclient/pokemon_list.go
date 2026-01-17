package httpclient

import (
	"encoding/json"
	"net/http"
)

func (c *Client) GetPokemons(cityName string) (Pokemon, error) {
	url := baseURL + "/location-area/" + cityName

	if val, ok := c.cache.Get(url); ok {
		PokemonResp := Pokemon{}
		err := json.Unmarshal(val, &PokemonResp)
		if err != nil {
			return Pokemon{}, err
		}

		return PokemonResp, nil
	}
	pokeResp := Pokemon{}
	req, error := http.NewRequest("GET", url, nil)
	if error != nil {
		return pokeResp, error
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return pokeResp, err
	}
	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&pokeResp); err != nil {
		return pokeResp, err
	}
	return pokeResp, nil
}
