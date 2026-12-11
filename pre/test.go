package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const filename = "couter"

func load() (map[string]int, error) {
	raw, err := os.ReadFile("couter")
	if errors.Is(err, os.ErrNotExist) {
		return map[string]int{}, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]int
	err = json.Unmarshal(raw, &m)
	if err != nil {
		return nil, err
	}
	return m, err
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
		fmt.Print("usage: add <note> | list")
		return
	}
	switch os.Args[1] {
	case "hit":
		if len(os.Args) < 3 {
			fmt.Println("os < 3")
			return
		}
		m, err := load()
		if err != nil {
			fmt.Println("Main load Error!")
			return
		}
		m[os.Args[2]]++
		err = save(m)
		if err != nil {
			fmt.Println("save error:", err)
			return
		}
		fmt.Printf("%s: %d\n", os.Args[2], m[os.Args[2]])
	case "list":
		m, err := load()
		if err != nil {
			fmt.Println("List Load error")
			return
		}
		if len(m) == 0 {
			fmt.Println("no counts yet")
			return
		}
		for word, key := range m {
			fmt.Printf("%s %d\n", word, key)
		}
	case "total":
		m, err := load()
		if err != nil {
			fmt.Println("total load error")
			return
		}
		var count int = 0
		for _, value := range m {
			count += value
		}
		fmt.Printf("total: %d\n", count)
	default:
		fmt.Println("unknow command:", os.Args[1])
	}
}
