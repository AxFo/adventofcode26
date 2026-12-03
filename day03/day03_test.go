package main

import (
	"testing"
)

func TestPart1Examples(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  int
	}{
		{"example 1", []string{"#...#", ".....", ".....", ".....", "#...#"}, 1},
		{"example 2", []string{".#..#", ".....", ".....", ".#..#", "....."}, 1},
		{"example 4", []string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"}, 1},
		{"example 5", []string{"#..#", ".##.", ".##.", "#..#"}, 2},
		{"example 9", []string{"#.#.#", ".....", "#.#.#", ".....", "#.#.#"}, 5},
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
