package pokeapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"pokedexcli/internal/pokecache"
	"time"
)

const (
	baseURL    = "https://pokeapi.co/api/v2"
	pokemonUrl = "https://pokeapi.co/api/v2/pokemon"
)

type LocationArea struct {
	Count    int                 `json:"count"`
	Next     *string             `json:"next"`
	Previous *string             `json:"previous"`
	Results  []map[string]string `json:"results"`
}

// Client -
type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
}

// NewClient -
func NewClient(timeout time.Duration, cacheTimeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(cacheTimeout),
	}
}

func (c *Client) GetLocation(pageUrl *string) (LocationArea, error) {
	url := baseURL + "/location-area?offset=0&limit=20"
	if pageUrl != nil {
		url = *pageUrl
	}

	var body []byte

	if val, found := c.cache.Get(url); found {
		body = val

	} else {

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return LocationArea{}, err
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return LocationArea{}, err
		}

		if resp.StatusCode > 299 {
			return LocationArea{}, errors.New("failed to connect")
		}

		defer resp.Body.Close()
		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return LocationArea{}, err
		}

		c.cache.Add(url, body)
	}

	var locationArea LocationArea
	err := json.Unmarshal(body, &locationArea)
	if err != nil {
		return LocationArea{}, err
	}

	return locationArea, nil
}

func (c *Client) ExploreLocation(locationName string) (AreaPokemons, error) {
	url := baseURL + "/location-area/" + locationName

	var body []byte

	if val, found := c.cache.Get(url); found {
		body = val

	} else {

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return AreaPokemons{}, err
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return AreaPokemons{}, err
		}

		if resp.StatusCode > 299 {
			return AreaPokemons{}, errors.New("failed to connect")
		}

		defer resp.Body.Close()
		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return AreaPokemons{}, err
		}

		c.cache.Add(url, body)
	}

	var areaPokemons AreaPokemons
	err := json.Unmarshal(body, &areaPokemons)
	if err != nil {
		return AreaPokemons{}, err
	}

	return areaPokemons, nil
}

func (c *Client) CatchPokemon(pokemonName string) (Pokemon, error) {
	url := pokemonUrl + "/" + pokemonName

	var body []byte

	if val, found := c.cache.Get(url); found {
		body = val

	} else {

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return Pokemon{}, err
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return Pokemon{}, err
		}

		if resp.StatusCode > 299 {
			return Pokemon{}, errors.New("failed to connect or pokemon don't exist")
		}

		defer resp.Body.Close()
		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return Pokemon{}, err
		}

		c.cache.Add(url, body)
	}

	var pokemon Pokemon
	err := json.Unmarshal(body, &pokemon)
	if err != nil {
		return Pokemon{}, err
	}

	return pokemon, nil
}
