package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Hello there")
	filePath := "marshal-unmarshal.go"

	data, err := os.ReadFile(filePath)

	if err != nil {
		fmt.Println("Error while reading")
	}

	fmt.Print(string(data))
}
