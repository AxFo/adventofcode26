package main

import (
	"fmt"
	"testing"
)

func TestPassword(t *testing.T) {
	got := password("abcde", 60, 8)
	want := "dceacbed"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStep(t *testing.T) {
	table := []struct {
		seed     string
		numSteps int
		want     string
	}{
		{"abcde", 1, "abcdea"},
		{"abcde", 2, "abcdeacb"},
		{"abcde", 3, "abcdeacbedc"},
		{"abcde", 4, "abcdeacbedccaed"},
		{"abcde", 5, "abcdeacbedccaedebcae"},
		{"abcde", 6, "abcdeacbedccaedebcaecdebca"},
		{"abcde", 7, "abcdeacbedccaedebcaecdebcaaccdebc"},
		{"abcde", 8, "abcdeacbedccaedebcaecdebcaaccdebcdeaccdeb"},
		{"abcde", 9, "abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccde"},
	}

	for _, tt := range table {
		t.Run(fmt.Sprintf("%d steps", tt.numSteps), func(t *testing.T) {
			pwg := PasswordGenerator{value: tt.seed}
			for range tt.numSteps {
				pwg.step()
			}

			if pwg.value != tt.want {
				t.Errorf("got %q want %q", pwg.value, tt.want)
			}
		})
	}
	pwg := PasswordGenerator{"abcde", 0}

	pwg.step()
	got := pwg.value
	want := "abcdea"

	if got != want {
		t.Errorf("got %q, expected %q", got, want)
	}
}
