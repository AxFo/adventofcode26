package main

import (
	"testing"
)

// func TestParseNumberOfPairs(t *testing.T) {

// 	tests := []struct {
// 		line string
// 		want int
// 	}{
// 		{"#...#", 1},
// 		{"#.#.#", 3},
// 		{"#####", 10},
// 	}

// 	for _, tt := range tests {
// 		t.Run(fmt.Sprintf("number of pairs %q", tt.line), func(t *testing.T) {
// 			got := len(parse(tt.line))

// 			if got != tt.want {
// 				t.Errorf("parse(%q) = %d, want %d", tt.line, got, tt.want)
// 			}
// 		})
// 	}
// }

// func TestParseTokens(t *testing.T) {

// 	tests := []struct {
// 		line string
// 		want []int
// 	}{
// 		{"#...#", []int{17}},
// 		{"#.#.#", []int{5, 17, 20}},
// 		{"#####", []int{3, 5, 9, 17, 6, 10, 18, 12, 20, 24}},
// 	}

// 	for _, tt := range tests {
// 		t.Run(fmt.Sprintf("tokens %q", tt.line), func(t *testing.T) {
// 			got := parse(tt.line)

// 			if slices.Compare(got, tt.want) != 0 {
// 				t.Errorf("parse(%q) = %d, want %d", tt.line, got, tt.want)
// 			}
// 		})
// 	}
// }

// func TestCounts(t *testing.T) {
// 	lines := []string{"#...#", "#.#.#", "#####"}
// 	got := countTokens(lines)

// 	want := map[int]int{
// 		3:  1,
// 		5:  2,
// 		6:  1,
// 		9:  1,
// 		10: 1,
// 		12: 1,
// 		17: 3,
// 		18: 1,
// 		20: 2,
// 		24: 1,
// 	}

// 	if !reflect.DeepEqual(got, want) {
// 		t.Errorf("countTokens(%q) = %d, want %d", lines, got, want)
// 	}
// }

func TestPart1Examples(t *testing.T) {
	tests := []struct {
		name  string
		lines [][]rune
		want  int
	}{
		{"example 1", [][]rune{[]rune("#...#"), []rune("....."), []rune("....."), []rune("....."), []rune("#...#")}, 1},
		{"example 2", [][]rune{[]rune(".#..#"), []rune("....."), []rune("....."), []rune(".#..#"), []rune(".....")}, 1},
		{"example 4", [][]rune{[]rune("#.###"), []rune(".##.#"), []rune("##.##"), []rune(".#.#."), []rune(".##.#")}, 1},
		{"example 5", [][]rune{[]rune("#..#"), []rune(".##."), []rune(".##."), []rune("#..#")}, 2},
		{"example 9", [][]rune{[]rune("#.#.#"), []rune("....."), []rune("#.#.#"), []rune("....."), []rune("#.#.#")}, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.lines)

			if got != tt.want {
				t.Errorf("part1(%q) = %d, want %d", tt.lines, got, tt.want)
			}
		})
	}
}
