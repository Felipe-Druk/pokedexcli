package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Print("Welcome to the Pokedex!\n\n")
	fmt.Print("If you need help use de <help> commad\n")
	scanner := bufio.NewScanner(os.Stdin)

	for {
		var input string
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input = scanner.Text()
		words := cleanInput(input)
		jumps := 0
		for w := range words {
			if jumps > 0 {
				jumps--
				continue
			}
			if cmd, exists := commands[strings.ToLower(words[w])]; exists {
				err := cmd.callback(words[w:]...)
				jumps = int(cmd.numArgs)
				if err != nil {
					fmt.Printf("Error executing command %s: %v\n", words[w], err)
				}
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}
