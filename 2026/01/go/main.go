package main

import (
	"fmt"
	"os"
)

func main() {
	input, err := os.ReadFile("../_input.txt")
	if err != nil {
		fmt.Println(err)
	}

	res, err := PartOne(string(input))
	if err != nil {
		fmt.Print(err)
	}

	fmt.Printf("one: %v", res)

	res, err = PartTwo(string(input))
	if err != nil {
		fmt.Print(err)
	}
	fmt.Printf("two: %v", res)
}
