package main

import "testing"

func TestOperations(t *testing.T) {

	got := terminal{x: 5, y: 6}.evaluate()
	want := location{5, 6}

	if got != want {
		t.Errorf("expected %v, got %v", got, want)
	}
}

func TestExample(t *testing.T) {

	got := center{
		a: terminal{"F", 9960, 13817},
		b: offset{
			name: "C",
			from: center{
				name: "D",
				a:    terminal{"E", 10379, 13888},
				b: offset{
					name: "B",
					from: terminal{"A", 10606, 13707},
					dx:   17,
					dy:   -161,
				},
			},
			dx: -91,
			dy: 60,
		}}.evaluate()
	want := location{10185, 13797}

	if got != want {
		t.Errorf("expected %v, got %v", got, want)
	}
}
