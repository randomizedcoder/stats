// perf-ab: head-only

package gen

import "testing"

// TestUseMovingDeque pins the switch from scanning to the deque to
// the two window crossovers and to the count of complete windows,
// for a float and an integer type.
func TestUseMovingDeque(t *testing.T) {
	cases := []struct {
		description string
		windows     int
		window      int
		float       bool
		integer     bool
	}{
		{"few complete windows never use the deque", 63, 1000, false, false},
		{"64 windows, below both window crossovers", 64, movingDequeFloatWindow - 1, false, false},
		{"64 windows, at the float crossover", 64, movingDequeFloatWindow, true, false},
		{"64 windows, just below the integer crossover", 64, movingDequeIntegerWindow - 1, true, false},
		{"64 windows, at the integer crossover", 64, movingDequeIntegerWindow, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			if got := useMovingDeque[float64](tc.window, tc.windows); got != tc.float {
				t.Errorf("float64 window %d over %d windows: useMovingDeque = %v, expected %v", tc.window, tc.windows, got, tc.float)
			}
			if got := useMovingDeque[int64](tc.window, tc.windows); got != tc.integer {
				t.Errorf("int64 window %d over %d windows: useMovingDeque = %v, expected %v", tc.window, tc.windows, got, tc.integer)
			}
		})
	}
}
