package main

import (
	"fmt" 
	"strings"
	"bufio"
	"os"
	//"io"
	//"net/http"
	//"encoding/json"
	"time"
	"math/rand"
	//"github.com/bootdotdev/pokedexcli/internal/pokecache"
	"github.com/bootdotdev/pokedexcli/internal/pokeapi"
)

func main() {
	commands := map[string]cliCommand {
		"exit": {
			name: "exit",
			description: "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name: "help",
			description: "Displays a help message",
			callback: help,
		},
		"map": {
			name: "map",
			description: "Displays 20 map entries at a time",
			callback: displayMap,
		},
		"mapb": {
			name: "mapb",
			description: "Displays previous 20 map entries",
			callback: displayMapPrevious,
		},
		"explore": {
			name: "explore",
			description: "Displays list of pokemon in provided area",
			callback: explore,
		},
		"catch": {
			name: "catch",
			description: "Attempts to catch a specified Pokemon",
			callback: catch,
		},
		"inspect": {
			name: "inspect",
			description: "Displays detailed information about a Pokemon",
			callback: inspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "Lists all caught Pokemon",
			callback: pokedex,
		},
	}
	conf := Config{
		Next: "https://pokeapi.co/api/v2/location-area/",
		Prev: "",
		Client: pokeapi.NewClient(time.Second * 5),
		Pokedex: make(map[string]pokeapi.PokemonResponse),
		Commands: commands,
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		next := scanner.Scan()
		if next == true {
			input := CleanInput(scanner.Text())
			com, ok := commands[input[0]]
			args := input[1:]
			if ok {
				_ = com.callback(&conf, args)
			}
			if ok == false{
				fmt.Println("Unknown command")
			}
			
		}
	}
}

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, []string) error
}

type Config struct {
	Next string
	Prev string
	Client pokeapi.Client
	Pokedex map[string]pokeapi.PokemonResponse
	Commands map[string]cliCommand
}





func CleanInput(text string) []string {
	if len(text) == 0 {
		return []string{}
	}
	lowerString := strings.ToLower(text)
	//fmt.Printf("DEBUG lowerString: %sDEBUG len(text): %d", lowerString, len(text))
	//splitString := strings.Split(lowerString, " ")
	//fmt.Printf("DEBUG splitString: %s\nDEBUG len(splitString): %d", splitString,len(splitString))
	return strings.Fields(lowerString)
}

func commandExit(conf *Config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func help(conf *Config, args []string) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for i, j := range conf.Commands {
		fmt.Printf("%s: %s\n", i, j.description)
	}
	return nil
}

func displayMap(conf *Config, args []string) error {
	currentLocation := pokeapi.LocationAreaResponse{}
	//whole block of pokeapi goes here
	data, err := conf.Client.GetApiData(conf.Next)
	if err != nil {
		return err
	}
	err = pokeapi.ParseLocationData(&currentLocation, data)
	if err != nil {
		return err
	}
	for i := range currentLocation.Results {
		fmt.Println(currentLocation.Results[i].Name)
	}
	conf.Next = *currentLocation.Next
	if currentLocation.Previous != nil {
		conf.Prev = *currentLocation.Previous
	}
	return nil
}

func displayMapPrevious(conf *Config, args []string) error {
	if conf.Prev == "" {
		fmt.Println("You are on the first page!")
		return nil
	}
	conf.Next = conf.Prev
	err := displayMap(conf, args)
	if err != nil {
		return err
	}
	return nil
}

func explore(conf *Config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("Not enough arguments provided")
	}
	currentArea := pokeapi.ExploreAreaResponse{}
	data, err := conf.Client.GetApiData("https://pokeapi.co/api/v2/location-area/" + args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", args[0])
	err = pokeapi.ParseAreaData(&currentArea, data)
	if err != nil {
		return err
	}
	if len(currentArea.PokemonEncounters) > 0 {
		fmt.Println("Found Pokemon:")
	}
	for i := range currentArea.PokemonEncounters {
		fmt.Printf(" - %s\n", currentArea.PokemonEncounters[i].Pokemon.Name)
	}
	return nil
}

func catch(conf *Config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("Not enough arguments provided")
	}
	currentPokemon := pokeapi.PokemonResponse{}
	data, err := conf.Client.GetApiData("https://pokeapi.co/api/v2/pokemon/" + args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])
	err = pokeapi.ParsePokemonData(&currentPokemon, data)
	if err != nil {
		return err
	}
	fmt.Printf("DEBUG: base_experience == %d\n", currentPokemon.BaseExperience)
	caught := rand.Intn(currentPokemon.BaseExperience) < 100
	if caught == true {
		fmt.Printf("%s was caught!\n", args[0])
		conf.Pokedex[args[0]] = currentPokemon
		fmt.Printf("Pokedex entries: %d\n", len(conf.Pokedex))
		return nil
	}
	fmt.Printf("%s escaped!\n", args[0])
	return nil
}

func inspect(conf *Config, args []string) error {
	if len(args) < 0 {
		return fmt.Errorf("Not enough arguments provided")
	}
	currentPokemon, ok := conf.Pokedex[args[0]]
	if ok == false {
		fmt.Println("You have not caught that Pokemon")
		return nil
	}
	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\n", currentPokemon.Name, currentPokemon.Height, currentPokemon.Weight)
	fmt.Printf("Stats:\n")
	for _, i := range currentPokemon.Stats {
		fmt.Printf(" -%s: %d\n", i.Stat.Name, i.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, i := range currentPokemon.Types {
		fmt.Printf(" - %s\n", i.Type.Name)
	}
	return nil
}

func pokedex(conf *Config, args []string) error {
	fmt.Println("Your Pokedex:")
	for i := range conf.Pokedex {
		fmt.Printf(" - %s\n", i)
	}
	return nil
}