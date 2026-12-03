package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const filename = "notes.json"

func loadNote() ([]string, error) {
	raw, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return []string{}, nil
	}
	var list []string
	err = json.Unmarshal(raw, &list)
	return list, err
}

func saveNote(list []string) error {
	data, err := json.MarshalIndent(list, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: add <note> | list")
		return
	}
	switch os.Args[1] {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("os < 3 add")
			return
		}
		list, err := loadNote()
		if err != nil {
			fmt.Println("load error:", err)
			return
		}
		list = append(list, os.Args[2])
		err = saveNote(list)
		if err != nil {
			fmt.Println("save error:", err)
			return
		}
		fmt.Println("added:", os.Args[2])

	case "list":
		if len(os.Args) < 2 {
			fmt.Println("os < 3 list")
			return
		}
		list, err := loadNote()
		if err != nil {
			fmt.Println("load err list:", err)
			return
		}
		if len(list) == 0 {
			fmt.Println("no notes yet")
			return
		}
		for i, note := range list {
			fmt.Printf("%d. %s\n", i+1, note)
		}
		fmt.Println(list)
	default:
		fmt.Println("unknow command:", os.Args[1])
	}

}
