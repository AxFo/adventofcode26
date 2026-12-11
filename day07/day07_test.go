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
		a: &reference{"F", terminal{"F", 9960, 13817}},
		b: &reference{"C", offset{
			name: "C",
			from: &reference{"D", center{
				name: "D",
				a:    &reference{"E", terminal{"E", 10379, 13888}},
				b: &reference{"B", offset{
					name: "B",
					from: &reference{"A", terminal{"A", 10606, 13707}},
					dx:   17,
					dy:   -161,
				}},
			}},
			dx: -91,
			dy: 60,
		}}}.evaluate()
	want := location{10185, 13797}

	if got != want {
		t.Errorf("expected %v, got %v", got, want)
	}
}
