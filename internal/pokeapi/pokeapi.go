package pokeapi

import(
	"encoding/json"
	"net/http"
	"fmt"
	"time"
	//"strings"
	//"os"
	"io"
	"github.com/bootdotdev/pokedexcli/internal/pokecache"
)

type Client struct {
	Cache *pokecache.Cache
}

func NewClient (interval time.Duration) Client {
	newClient := Client{Cache: pokecache.NewCache(interval)}
	return newClient
}

type LocationAreaResponse struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type ExploreAreaResponse struct {
	PokemonEncounters []struct {
			Pokemon struct {
				Name string `json:"name"`
			} `json:"pokemon"`
		} `json:"pokemon_encounters"`
}

type PokemonResponse struct {
	BaseExperience int `json:"base_experience"`
	Height int `json:"height"`
	Weight int `json:"weight"`
	Name string `json:"name"`
	Stats []struct {
		Stat struct {
			Name string `json:"name"`
		} `json:"stat"`
		BaseStat int `json:"base_stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func (c *Client) GetApiData(url string) ([]byte, error){
	body, ok := c.Cache.Get(url)
	if ok {
		return body, nil
	}
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err = io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode > 299 {
		return nil, fmt.Errorf("Response failed with status code: %d", res.StatusCode)
	}
	c.Cache.Add(url, body)
	return body, nil
}

func ParseLocationData(currentLocation *LocationAreaResponse, data []byte) error {
	err := json.Unmarshal(data, currentLocation)
	if err != nil {
		return err
	}
	return nil
}

func ParseAreaData(currentArea *ExploreAreaResponse, data []byte) error {
	err := json.Unmarshal(data, currentArea)
	if err != nil {
		return err
	}
	return nil
}

func ParsePokemonData(currentPokemon *PokemonResponse, data []byte) error {
	err := json.Unmarshal(data, currentPokemon)
	if err != nil {
		fmt.Printf("Error parsing Pokemon data")
		fmt.Println(err)
		return err
	}
	return nil
}