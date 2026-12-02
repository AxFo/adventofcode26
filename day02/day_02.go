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

type robot interface {
	move(commands []rune) int
}

type simpleRobot struct {
}

type optimizedRobot struct {
}

func (r simpleRobot) move(commands []rune) int {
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

func (r optimizedRobot) move(commands []rune) int {
	numRunes := len(runeMap)

	group := 0
	position := 0
	for len(commands) > 0 {
		bestIndex := -1
		bestStep := 0
		for i, c := range commands {
			value := runeMap[c]
			step := value - position
			if value <= position {
				step += numRunes
			}
			if step > bestStep {
				bestStep = step
				bestIndex = i
			}
			if step == numRunes {
				break
			}
		}
		if bestIndex == -1 {
			panic("how does this happen?")
		}

		value := runeMap[commands[bestIndex]]
		if value <= position {
			group++
		}
		position = value

		last := len(commands) - 1
		commands[bestIndex] = commands[last]
		commands = commands[:last]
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

	r1 := simpleRobot{}
	part1 := r1.move(commands)
	fmt.Println("Part 1:", part1)

	r2 := optimizedRobot{}
	part2 := r2.move(commands)
	fmt.Println("Part 2:", part2)

}
