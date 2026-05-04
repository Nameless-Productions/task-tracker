package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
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
	case ("put"):
		if len(args) <= 2 {
			log.Fatal("No todo provided")
		}
		text := args[2]


		file, err := os.ReadFile("todos.json")
		if err != nil {
			os.WriteFile("todos.json", []byte("[]"), 0644)
			file, _ = os.ReadFile("todos.json")
		}

		var items []string
		json.Unmarshal(file, &items)
		items = append(items, text)
		data, _ := json.MarshalIndent(items, "", "")
		os.WriteFile("todos.json", data, 0644)

	case ("delete"):
		if len(args) <= 2 {
			log.Fatal("No index provided")
		}
		index := args[2]

		file, err := os.ReadFile("todos.json")
		if err != nil {
			fmt.Println("Done!")
			return
		}

		var items []string
		json.Unmarshal(file, &items)

		i, err := strconv.Atoi(index)
		if err != nil {
			log.Fatal("Invalid index")
		}
		items = append(items[:i], items[i+1:]...)

		data, _ := json.MarshalIndent(items, "", "")
		os.WriteFile("todos.json", []byte(data), 0644)

		fmt.Println("Done!")
	}
}