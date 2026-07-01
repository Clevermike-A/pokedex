package main

import (
	"bufio"
	"fmt"
	"os"
	"pokedex/internal/pokeapi"
	"pokedex/internal/pokecache"
	"time"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()

	cfg := &config{
		nextUrl:     nil,
		previousUrl: nil,
		cache:       pokecache.NewCache(5 * time.Minute),
		pokedex:     make(map[string]pokeapi.Pokemon), // Initialize your map here!
	}

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}

		cleaned := cleanInput(scanner.Text())
		if len(cleaned) == 0 {
			continue
		}

		commandName := cleaned[0]
		args := cleaned[1:]

		command, exists := commands[commandName]
		if exists {
			err := command.callback(cfg, args)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
