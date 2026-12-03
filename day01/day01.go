package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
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
		return fmt.Errorf("usage: %s <input-file>", os.Args[0])
	}
	inputFile := os.Args[1]

	counts, err := loadCounts(inputFile)
	if err != nil {
		return fmt.Errorf("unable to load input file: %w\n", err)
	}

	top := topKeys(counts, 3, true)
	part1 := product(top)
	fmt.Printf("Part 1: %9d (%v)\n", part1, top)

	bot := topKeys(counts, 3, false)
	part2 := product(bot)
	fmt.Printf("Part 2: %9d (%v)\n", part2, bot)

	return nil
}

// loadCounts reads one integer per line and returns how often each occurs.
// Blank lines are ignored.
func loadCounts(inputFile string) (map[int]int, error) {
	f, err := os.Open(inputFile)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	ids := make(map[int]int)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		id, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d (%q): %w", lineNumber, line, err)
		}

		ids[id]++
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

// topKeys returns up to k keys ordered by their count (highest first if
// descending, otherwise lowest first). Ties are broken by smaller key.
func topKeys(counts map[int]int, k int, descending bool) []int {
	type kv struct {
		key   int
		count int
	}

	entries := make([]kv, 0, len(counts))
	for key, count := range counts {
		entries = append(entries, kv{key: key, count: count})
	}

	slices.SortFunc(entries, func(a, b kv) int {
		byCount := cmp.Compare(a.count, b.count)
		if descending {
			byCount = -byCount
		}
		// Tie-breaker by key for deterministic output
		return cmp.Or(byCount, cmp.Compare(a.key, b.key))
	})

	n := min(k, len(entries))
	result := make([]int, n)
	for i := range n {
		result[i] = entries[i].key
	}
	return result
}

// product multiplies nums together. It returns 0 for an empty slice.
// Overflow is not detected.
func product(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	total := 1
	for _, n := range nums {
		total *= n
	}
	return total
}
