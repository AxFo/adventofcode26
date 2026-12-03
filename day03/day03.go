package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: %s <input-file>\n", os.Args[0])
	}
	inputFile := os.Args[1]

	lines, err := readLines(inputFile)
	if err != nil {
		return err
	}

	solution1 := part1(lines)
	fmt.Println("Part 1:", solution1)

	return nil
}

// readLines loads all lines in the inputFile and returns them as a slice
func readLines(inputFile string) ([]string, error) {
	f, err := os.Open(inputFile)
	if err != nil {
		return nil, fmt.Errorf("Error while opening the input file: %w", err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)
	var lines []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("Error while scanning the input file: %w", err)
	}

	return lines, nil
}

// parse returns the indices of all '#' runes in the given line
func parse(line string) []int {
	var indices []int
	index := 0
	for _, r := range line {
		if r == '#' {
			indices = append(indices, index)
		}
		index++
	}
	return indices
}

func part1(lines []string) int {
	numSquares := 0
	for r, line := range lines {
		indices := parse(line)
		// fmt.Printf("line %d indices: %v\n", r, indices)
		for i := range len(indices) {
			first := indices[i]
			for j := i + 1; j < len(indices); j++ {
				second := indices[j]
				squareRow := r + (second - first)
				if squareRow < len(lines) && lines[squareRow][first] == '#' && lines[squareRow][second] == '#' {
					// fmt.Printf("found square: %d,%d -> %d,%d | %d,%d -> %d,%d\n", r, first, r, second, squareRow, first, squareRow, second)
					numSquares++
				}
			}
		}
	}
	return numSquares
}
