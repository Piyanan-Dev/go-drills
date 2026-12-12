package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
)

const filename = "books.json"

type Books struct {
	Title string
	Pages int
}

func load() ([]Books, error) {
	raw, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		return []Books{}, nil
	}
	var list []Books
	err = json.Unmarshal(raw, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func save(list []Books) error {
	data, err := json.MarshalIndent(list, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: add <title> <pages>")
		return
	}

	switch os.Args[1] {
	case "add":
		if len(os.Args) < 4 {
			fmt.Println("usage: add <title> <pages>")
			return
		}
		page, err := strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Println("invalid pages: abc")
			return
		}
		b := Books{Title: os.Args[2], Pages: page}
		list, err := load()
		if err != nil {
			return
		}
		list = append(list, b)
		err = save(list)
		if err != nil {
			return
		}
		fmt.Printf("added: %s (%s)\n", os.Args[2], os.Args[3])

	case "list":
		list, err := load()
		if err != nil {
			fmt.Println("load error", err)
			return
		}
		if len(list) == 0 {
			fmt.Println("no books yet")
			return
		}
		for i, books := range list {
			fmt.Printf("%d. %s (%d หน้า)\n", i+1, books.Title, books.Pages)
		}

	case "total":
		list, err := load()
		if err != nil {
			return
		}
		var total int = 0
		for _, Books := range list {
			total += Books.Pages
		}
		fmt.Println("total pages: ", total)
	default:
		fmt.Println("Invalid Input!")
		return
	}
}
