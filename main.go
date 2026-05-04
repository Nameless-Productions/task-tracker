package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := os.Args
	command := args[1]

	switch command {
	case ("list"):
		file, err := os.ReadFile("todos.json")
		if err != nil {
			fmt.Println("No todos!")
			return
		}

		var items []string
		json.Unmarshal(file, &items)

		for i, item := range items {
			fmt.Println(i, item)
		}
	}
}