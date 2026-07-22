package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// this scanner will stop everything and wait for input later using scanner.Scan
	scanner := bufio.NewScanner(os.Stdin)
	var conf config

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := cleanInput(scanner.Text())
		commandInput := userInput[0]

		commands := getCommands()

		if command, found := commands[commandInput]; found {
			/*
				fmt.Println("Beginning state:")
				if conf.Next == nil {
					fmt.Println("conf.Next is null")
				} else {
					fmt.Printf("conf.Next = %v\n", *conf.Next)
				}
				if conf.Previous == nil {
					fmt.Println("conf.Previous is null")
				} else {
					fmt.Printf("conf.Previous = %v\n", *conf.Previous)
				}
			*/
			command.callback(&conf)
			/*
				fmt.Println("Ending state:")
				if conf.Next == nil {
					fmt.Println("conf.Next is null")
				} else {
					fmt.Printf("conf.Next = %v\n", *conf.Next)
				}
				if conf.Previous == nil {
					fmt.Println("conf.Previous is null")
				} else {
					fmt.Printf("conf.Previous = %v\n", *conf.Previous)
				}
			*/
		} else {
			// key (command) not found in map (registry)
			fmt.Println("Unknown command")
		}
	}
}
