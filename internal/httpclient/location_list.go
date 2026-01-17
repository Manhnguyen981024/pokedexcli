package httpclient

import (
	"encoding/json"
	"net/http"
)

func (c *Client) GetLocations(pageURL *string) (PokedexResp, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}
	if val, ok := c.cache.Get(url); ok {
		locationsResp := PokedexResp{}
		err := json.Unmarshal(val, &locationsResp)
		if err != nil {
			return PokedexResp{}, err
		}

		return locationsResp, nil
	}
	pokeResp := PokedexResp{}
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
