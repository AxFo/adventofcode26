package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
)

type PasswordGenerator struct {
	value     string
	iteration int
}

func (p *PasswordGenerator) step() {
	p.iteration++
	iter := p.iteration

	var suffix []rune
	for i, r := range p.value {
		if i == iter*2-1 {
			break
		}
		if i < iter-1 {
			continue
		}
		suffix = append(suffix, r)
	}
	slices.Reverse(suffix)
	p.value += string(suffix)
}

func main() {
	seed := os.Args[1]
	start, err := strconv.Atoi(os.Args[2])
	if err != nil {
		panic(err)
	}
	length, err := strconv.Atoi(os.Args[3])
	if err != nil {
		panic(err)
	}

	part1 := password(seed, start, length)
	fmt.Println("Part 1:", part1)
}

func password(seed string, start, length int) string {
	pwg := PasswordGenerator{value: seed}
	for len(pwg.value) < start+length {
		pwg.step()
	}

	fmt.Println(pwg.value)
	asRune := []rune(pwg.value)
	return string(asRune[start-1 : start+length-1])
}
