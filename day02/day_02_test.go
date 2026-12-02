package main

import "testing"

func TestSingleMove(t *testing.T) {
	robot := simpleRobot{}

	t.Run("red", func(t *testing.T) {
		single('r', 6, robot, t)
	})

	t.Run("orange", func(t *testing.T) {
		single('o', 1, robot, t)
	})

	t.Run("yellow", func(t *testing.T) {
		single('y', 2, robot, t)
	})

	t.Run("green", func(t *testing.T) {
		single('g', 3, robot, t)
	})

	t.Run("blue", func(t *testing.T) {
		single('b', 4, robot, t)
	})

	t.Run("violet", func(t *testing.T) {
		single('v', 5, robot, t)
	})
}

func single(command rune, want int, robot robot, t testing.TB) {
	t.Helper()
	position := robot.move([]rune{command})

	if position != want {
		t.Errorf("expected %v, got %v", want, position)
	}
}

func TestMoveSequenceInGroup(t *testing.T) {
	t.Run("two moves in group", func(t *testing.T) {
		position := simpleRobot{}.move([]rune{'o', 'g'})
		want := 3

		if position != want {
			t.Errorf("expected %v, got %v", want, position)
		}
	})
}

func TestMoveMultipleGroups(t *testing.T) {
	t.Run("moves to second group", func(t *testing.T) {
		position := simpleRobot{}.move([]rune{'g', 'o'})
		want := 7

		if position != want {
			t.Errorf("expected %v, got %v", want, position)
		}
	})
}

func TestExamples1(t *testing.T) {
	robot := simpleRobot{}

	t.Run("Example 1", func(t *testing.T) {
		sequence("obbvb", 16, robot, t)
	})

	t.Run("Example 2", func(t *testing.T) {
		sequence("roygbv", 11, robot, t)
	})

	t.Run("Example 3", func(t *testing.T) {
		sequence("vbgyor", 30, robot, t)
	})

	t.Run("Example 4", func(t *testing.T) {
		sequence("vvvvvv", 35, robot, t)
	})
}

func TestExamples2(t *testing.T) {
	robot := optimizedRobot{}

	t.Run("Example 1", func(t *testing.T) {
		sequence("rybryb", 32, robot, t)
	})

	t.Run("Example 2", func(t *testing.T) {
		sequence("vrvbvg", 33, robot, t)
	})

	t.Run("Example 3", func(t *testing.T) {
		sequence("groovyyoyo", 55, robot, t)
	})

	t.Run("Example 4", func(t *testing.T) {
		sequence("roygbvroygbvroygbv", 103, robot, t)
	})
}

func sequence(commandSequence string, want int, robot robot, t testing.TB) {
	t.Helper()
	commands := []rune(commandSequence)

	position := robot.move(commands)
	if position != want {
		t.Errorf("expected %v, got %v", want, position)
	}

}

func TestSingleMoveOptimized(t *testing.T) {
	robot := simpleRobot{}

	t.Run("red", func(t *testing.T) {
		single('r', 6, robot, t)
	})

	t.Run("orange", func(t *testing.T) {
		single('o', 1, robot, t)
	})

	t.Run("yellow", func(t *testing.T) {
		single('y', 2, robot, t)
	})

	t.Run("green", func(t *testing.T) {
		single('g', 3, robot, t)
	})

	t.Run("blue", func(t *testing.T) {
		single('b', 4, robot, t)
	})

	t.Run("violet", func(t *testing.T) {
		single('v', 5, robot, t)
	})
}
