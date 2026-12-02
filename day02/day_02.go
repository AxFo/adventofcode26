package main

import (
	"fmt"
	"os"
)

var runeMap = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func move(commands []rune) int {
	numRunes := len(runeMap)

	group := 0
	position := 0
	for _, c := range commands {
		value := runeMap[c]
		if value <= position {
			group++
		}
		position = value
	}

	return group*numRunes + position
}

func main() {
	file := os.Args[1]
	input, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to open %v: %v", file, err)
	}

	commands := []rune(string(input))

	part1 := move(commands)

	fmt.Println("Part 1:", part1)
}
