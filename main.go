package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const filename = "counter.json"

func load() (map[string]int, error) {
	raw, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]int{}, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]int
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func save(m map[string]int) error {
	data, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: hit <word> | list | total")
		return
	}

	switch os.Args[1] {
	case "hit":
		if len(os.Args) < 3 {
			fmt.Println("usage: hit <word>")
			return
		}
		m, err := load()
		if err != nil {
			fmt.Println("load error:", err)
			return
		}
		m[os.Args[2]]++
		if err := save(m); err != nil {
			fmt.Println("save error:", err)
			return
		}
		fmt.Printf("%s: %d\n", os.Args[2], m[os.Args[2]])

	case "list":
		m, err := load()
		if err != nil {
			fmt.Println("load error:", err)
			return
		}
		if len(m) == 0 {
			fmt.Println("no counts yet")
			return
		}
		for word, count := range m {
			fmt.Printf("%s: %d\n", word, count)
		}

	case "total":
		m, err := load()
		if err != nil {
			fmt.Println("load error:", err)
			return
		}
		sum := 0
		for _, count := range m {
			sum += count
		}
		fmt.Printf("total: %d\n", sum)

	default:
		fmt.Println("unknown command:", os.Args[1])
	}
}
