package main

import (
	"fmt"
	"os"
)

// maps the runes to an index
var runeMap = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

// robot is used to easily test different methods for part 1 and 2
type robot interface {
	move(commands []rune) int
}

// simpleRobot is used for part 1
type simpleRobot struct {
}

// optimizedRobot is used for part 2
type optimizedRobot struct {
}

// nextPosition determines the location of the robot after getting the given command at its current location
func nextPosition(currentGroup, currentPosition int, command rune) (nextGroup int, nextPosition int) {
	value := runeMap[command]
	nextGroup = currentGroup
	if value <= currentPosition {
		nextGroup++
	}
	nextPosition = value
	return nextGroup, nextPosition
}

// move computes the robot position after processing the given commands in sequence (part 1)
func (r simpleRobot) move(commands []rune) int {
	numRunes := len(runeMap)

	group := 0
	position := 0
	for _, c := range commands {
		group, position = nextPosition(group, position, c)
	}

	return group*numRunes + position
}

// move computes the robot position after processing the given commands in optimized order (part 2)
func (r optimizedRobot) move(commands []rune) int {
	numRunes := len(runeMap)

	group := 0
	position := 0
	for len(commands) > 0 {
		bestIndex := -1
		bestStep := 0
		for i, c := range commands {
			value := runeMap[c]
			// get step size
			step := value - position
			if value <= position {
				step += numRunes
			}
			// keep track of largest step size
			if step > bestStep {
				bestStep = step
				bestIndex = i
			}
			// maximum step size reached
			if step == numRunes {
				break
			}
		}

		if bestIndex == -1 {
			panic("how does this happen?")
		}

		group, position = nextPosition(group, position, commands[bestIndex])

		commands = removeCommand(bestIndex, commands)
	}

	return group*numRunes + position
}

// removeCommand removes the command at the specified index by swap-and-pop
//
// Implementation note: moves the last element of the slice to the index that is
// removed and shortens the slice by one element at the end
func removeCommand(index int, commands []rune) []rune {
	last := len(commands) - 1
	commands[index] = commands[last]
	return commands[:last]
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
