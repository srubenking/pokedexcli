package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// this scanner will stop everything and wait for input later using scanner.Scan
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := cleanInput(scanner.Text())
		fmt.Printf("Your command was: %s\n", userInput[0])
	}
}
