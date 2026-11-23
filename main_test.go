package main

import "testing"

func TestMove(t *testing.T) {
	// Grid:  0 1 2
	//        3 4 5
	cases := []struct{ sel, dx, dy, want int }{
		{0, 1, 0, 1},  // right
		{1, 0, 1, 4},  // down
		{4, -1, 0, 3}, // left
		{4, 0, -1, 1}, // up
		{0, -1, 0, 0}, // left edge stops
		{2, 1, 0, 2},  // right edge stops, no wrap to next row
		{1, 0, -1, 1}, // top edge stops
		{5, 0, 1, 5},  // bottom edge stops
	}
	for _, c := range cases {
		if got := move(c.sel, c.dx, c.dy); got != c.want {
			t.Errorf("move(%d, %d, %d) = %d, want %d", c.sel, c.dx, c.dy, got, c.want)
		}
	}
}
