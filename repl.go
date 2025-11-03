package main

import (
	"bufio"
	"fmt"
	"os"
)

func startREPL(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			// EOF or read error; exit REPL loop
			break
		}
		line := scanner.Text()
		words := cleanInput(line)
		if len(words) == 0 {
			continue
		}

		name := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		cmd, ok := commands[name]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := cmd.callback(cfg, args); err != nil {
			fmt.Println(err)
		}
	}
}

