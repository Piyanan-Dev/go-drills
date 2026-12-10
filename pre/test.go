package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
)

const finlename = "scores.json"

func load() ([]int, error) {
	raw, err := os.ReadFile(finlename)
	if errors.Is(err, os.ErrNotExist) {
		return []int{}, nil
	}
	if err != nil {
		fmt.Println("Load Fail")
		return nil, err
	}
	var list []int
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func save(list []int) error {
	data, err := json.MarshalIndent(list, "", " ")
	if err != nil {
		fmt.Println("Save Fail")
		return err
	}
	return os.WriteFile(finlename, data, 0644)

}

func main() {
	if len(os.Args) < 2 {
		return
	}
	command := os.Args[1]
	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("usage:add<score>")
			return
		}
		n, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("invalid score: ", os.Args[2])
			return
		}
		list, err := load()
		if err != nil {
			fmt.Println("load error:", err)
			return
		}
		list = append(list, n)
		err = save(list)
		if err != nil {
			fmt.Println("Savelist Error", err)
			return
		}
		fmt.Println("added:", os.Args[2])
	case "list":
		list, err := load()
		if len(list) == 0 {
			fmt.Println("no score yet")
			return
		}
		if err != nil {
			fmt.Printf("No score yet: %e", err)
			return
		}
		for i := range list {
			fmt.Printf("%d. %d\n", i+1, list[i])
		}
	case "avg":
		list, err := load()
		if len(list) == 0 {
			fmt.Println("no score yet")
			return
		}
		if err != nil {
			fmt.Println("List Err")
			return
		}
		var average float64
		for i := range list {
			average += float64(list[i])
		}
		fmt.Printf("average: %.2f\n", average/float64(len(list)))
	default:
		fmt.Println("Invalid Input")
		return
	}
}
