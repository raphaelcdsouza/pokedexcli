package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/raphaelcdsouza/pokedexcli/internal/pokecache"
)

const APIBaseURL = "https://pokeapi.co/api/v2/"

func main() {
	buffer := bufio.NewScanner(os.Stdin)
	config := config{
		Next: APIBaseURL + "location-area",
		cache: pokecache.NewCache(10 * time.Minute),
	}

	for {
		fmt.Print("Pokedex > ")
		buffer.Scan()
		input := buffer.Text()

		inputList := cleanInput(input)
		commandName := inputList[0]
		commandArguments := inputList[1:]

		command, ok := commands[commandName]

		if ok {
			command.callback(&config, commandArguments...)
		} else {
			fmt.Printf("Unknown command: %s\n", input)
		}
	}
}
