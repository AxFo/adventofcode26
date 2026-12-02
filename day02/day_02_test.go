package main

import "testing"

func TestSingleMove(t *testing.T) {

	t.Run("red", func(t *testing.T) {
		single('r', 6, t)
	})

	t.Run("orange", func(t *testing.T) {
		single('o', 1, t)
	})

	t.Run("yellow", func(t *testing.T) {
		single('y', 2, t)
	})

	t.Run("green", func(t *testing.T) {
		single('g', 3, t)
	})

	t.Run("blue", func(t *testing.T) {
		single('b', 4, t)
	})

	t.Run("violet", func(t *testing.T) {
		single('v', 5, t)
	})
}

func single(command rune, want int, t testing.TB) {
	t.Helper()
	position := move([]rune{command})

	if position != want {
		t.Errorf("expected %v, got %v", want, position)
	}
}

func TestMoveSequenceInGroup(t *testing.T) {
	t.Run("two moves in group", func(t *testing.T) {
		position := move([]rune{'o', 'g'})
		want := 3

		if position != want {
			t.Errorf("expected %v, got %v", want, position)
		}
	})
}

func TestMoveMultipleGroups(t *testing.T) {
	t.Run("moves to second group", func(t *testing.T) {
		position := move([]rune{'g', 'o'})
		want := 7

		if position != want {
			t.Errorf("expected %v, got %v", want, position)
		}
	})
}

func TestExamples(t *testing.T) {
	t.Run("Example 1", func(t *testing.T) {
		sequence("obbvb", 16, t)
	})

	t.Run("Example 2", func(t *testing.T) {
		sequence("roygbv", 11, t)
	})

	t.Run("Example 3", func(t *testing.T) {
		sequence("vbgyor", 30, t)
	})

	t.Run("Example 4", func(t *testing.T) {
		sequence("vvvvvv", 35, t)
	})
}

func sequence(commandSequence string, want int, t testing.TB) {
	t.Helper()
	commands := []rune(commandSequence)

	position := move(commands)
	if position != want {
		t.Errorf("expected %v, got %v", want, position)
	}

}
