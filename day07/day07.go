package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var terminalRegex = regexp.MustCompile(`([A-Z]*)\b is at (-?[0-9]*),(-?[0-9]*)`)
var offsetRegex = regexp.MustCompile(`([A-Z]*) is ([-+]?[0-9]*),([-+]?[0-9]*) from ([A-Z]*)`)
var centerRegex = regexp.MustCompile(`([A-Z]*) is between ([A-Z]*) and ([A-Z]*)`)

func main() {
	a := &terminal{"test", 1, 2}
	b := &reference{"ref", a}
	fmt.Printf("%s\n", b)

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

	lookup, err := loadInput(inputFile)
	if err != nil {
		return fmt.Errorf("error loading input: %w", err)
	}

	fmt.Printf("%v\n", lookup)

	shovel, ok := lookup["SHOVEL"]
	if !ok {
		return fmt.Errorf("SHOVEL not in data")
	}
	fmt.Println("Part 1:", shovel.evaluate())

	x, ok := lookup["X"]
	if !ok {
		return fmt.Errorf("X not in data")
	}
	fmt.Println("Part 2:", x.evaluate())

	return nil
}

func loadInput(inputFile string) (map[string]*reference, error) {
	f, err := os.Open(inputFile)
	if err != nil {
		return nil, fmt.Errorf("unable to open file: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	result := make(map[string]*reference)
	var match []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		match = terminalRegex.FindStringSubmatch(line)
		if match != nil {
			fmt.Printf("terminal %v\n", match[1:])
			name := match[1]
			x, err := strconv.Atoi(match[2])
			if err != nil {
				return nil, fmt.Errorf("failed to parse terminal.x: %w", err)
			}
			y, err := strconv.Atoi(match[3])
			if err != nil {
				return nil, fmt.Errorf("failed to parse terminal.y: %w", err)
			}
			getRef(result, name).target = terminal{name, x, y}
			continue
		}

		match = offsetRegex.FindStringSubmatch(line)
		if match != nil {
			fmt.Printf("offset %v\n", match[1:])
			name := match[1]
			dx, err := strconv.Atoi(match[2])
			if err != nil {
				return nil, fmt.Errorf("failed to parse offset.dx: %w", err)
			}
			dy, err := strconv.Atoi(match[3])
			if err != nil {
				return nil, fmt.Errorf("failed to parse offset.dy: %w", err)
			}
			from := match[4]
			getRef(result, name).target = offset{name, getRef(result, from), dx, dy}

			// fmt.Printf("from: " + from + " ")
			// reverse, ok := result[from]
			// if !ok || reverse.target == nil {
			// 	fmt.Println("inserting reverse")
			// 	getRef(result, from).target = offset{from, getRef(result, name), -dx, -dy}
			// }
			continue
		}

		match = centerRegex.FindStringSubmatch(line)
		if match != nil {
			fmt.Printf("center %v\n", match[1:])
			name := match[1]
			getRef(result, name).target = center{name, getRef(result, match[2]), getRef(result, match[3])}
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("Error while scanning the input file: %w", err)
	}
	return result, nil
}

func getRef(table map[string]*reference, name string) *reference {
	ref, ok := table[name]
	if !ok {
		ref = &reference{name: name}
		table[name] = ref
	}
	return ref
}

type location struct {
	x int
	y int
}

type expression interface {
	evaluate() location
}

type terminal struct {
	name string
	x    int
	y    int
}

func (t terminal) evaluate() location {
	fmt.Printf("%s\n", t)
	return location{t.x, t.y}
}

func (t terminal) String() string {
	return fmt.Sprintf("%s=(%d,%d)", t.name, t.x, t.y)
}

type offset struct {
	name string
	from *reference
	dx   int
	dy   int
}

func (o offset) evaluate() location {
	fmt.Printf("%s\n", o)
	loc := o.from.evaluate()
	return location{loc.x + o.dx, loc.y + o.dy}
}

func (o offset) String() string {
	return fmt.Sprintf("%s=%s+(%d,%d)", o.name, o.from.name, o.dx, o.dy)
}

type center struct {
	name string
	a    *reference
	b    *reference
}

func (c center) evaluate() location {
	fmt.Printf("%s\n", c)
	locA := c.a.evaluate()
	locB := c.b.evaluate()

	x := (locA.x + locB.x) / 2
	y := (locA.y + locB.y) / 2
	return location{x, y}
}

func (c center) String() string {
	return fmt.Sprintf("%s=center(%s,%s)", c.name, c.a.name, c.b.name)
}

type reference struct {
	name   string
	target expression
}

func (r *reference) evaluate() location {
	if r.target == nil {
		panic(fmt.Sprintf("unresolved expression: %s", r.name))
	}
	return (r.target).evaluate()
}

func (r *reference) String() string {
	return fmt.Sprint(r.target)
}
