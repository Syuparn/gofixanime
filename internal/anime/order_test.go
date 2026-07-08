package anime

import (
	"reflect"
	"testing"
)

func TestVisitedPositions(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		// n=5: (2^i - 1) mod 5 = 0, 1, 3, 2, 0, ...
		{5, []int{0, 1, 3, 2}},
		// n=3: 0, 1, 0, ... position 2 is never visited
		{3, []int{0, 1}},
		// n=6: 0, 1, 3, 1, 3, ... even numbers have a prior period
		{6, []int{0, 1, 3}},
		// n=7: 0, 1, 3, 0, ...
		{7, []int{0, 1, 3}},
		// n=11: 2 is a primitive root mod 11, all 10 positions are visited
		{11, []int{0, 1, 3, 7, 4, 9, 8, 6, 2, 5}},
	}
	for _, tt := range tests {
		if got := visitedPositions(tt.n); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("visitedPositions(%d) = %v, want %v", tt.n, got, tt.want)
		}
	}
}

func TestAnimatable(t *testing.T) {
	tests := []struct {
		n    int
		want bool
	}{
		{1, false},
		{2, false},
		{4, false},
		{8, false},
		{16, false},
		{3, true},
		{5, true},
		{6, true},
		{7, true},
		{9, true},
		{12, true},
	}
	for _, tt := range tests {
		if got := animatable(tt.n); got != tt.want {
			t.Errorf("animatable(%d) = %v, want %v", tt.n, got, tt.want)
		}
	}
}

func TestUnshownFrames(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		// n=5 visits 4 positions, frame 4 is never shown
		{5, []int{4}},
		{3, []int{2}},
		{6, []int{3, 4, 5}},
		// n=11 visits 10 positions, only frame 10 is never shown
		{11, []int{10}},
	}
	for _, tt := range tests {
		if got := UnshownFrames(tt.n); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("UnshownFrames(%d) = %v, want %v", tt.n, got, tt.want)
		}
	}
}

func TestPosToFrame(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		// visit order [0,1,3,2] gets frames 0..3; leftover position 4 gets frame 4
		{5, []int{0, 1, 3, 2, 4}},
		// visit order [0,1] gets frames 0,1; position 2 gets frame 2
		{3, []int{0, 1, 2}},
		// visit order [0,1,3]; remaining positions 2,4,5 get frames 3,4,5 in order
		{6, []int{0, 1, 3, 2, 4, 5}},
	}
	for _, tt := range tests {
		if got := posToFrame(tt.n); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("posToFrame(%d) = %v, want %v", tt.n, got, tt.want)
		}
	}
}
