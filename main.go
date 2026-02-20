package main

import (
	"bufio"
	"fmt"
	"os"
	"pokedexcli/internal/pokecache"
	"time"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()
	cache := pokecache.NewCache(5 * time.Minute)

	cfg := &config{
		caughtPokemon:       make(map[string]Pokemon),
		cache:               cache,
		nextLocationUrl:     nil,
		previousLocationUrl: nil,
	}

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := words[1:]

		command, exist := commands[commandName]
		if exist {
			err := command.callback(cfg, args)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
