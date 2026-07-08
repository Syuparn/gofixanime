package anime

import (
	"reflect"
	"testing"
)

func TestBuildNames(t *testing.T) {
	tests := []struct {
		name   string
		frames []Frame
		p2f    []int
		want   [][]string // want[pos][row]
	}{
		{
			name: "trailing underscores equal to row index are appended",
			frames: []Frame{
				{"_O_", "O_O"},
				{"OOO", "___"},
			},
			p2f: []int{0, 1},
			want: [][]string{
				{"_O_", "O_O_"},
				{"OOO", "____"},
			},
		},
		{
			name: "follows posToFrame reordering",
			frames: []Frame{
				{"AA"},
				{"BB"},
				{"CC"},
			},
			p2f: []int{0, 2, 1},
			want: [][]string{
				{"AA"},
				{"CC"},
				{"BB"},
			},
		},
		{
			name: "appends underscore on name collision",
			frames: []Frame{
				{"AA"},
				{"AA"},
				{"AA"},
			},
			p2f: []int{0, 1, 2},
			want: [][]string{
				{"AA"},
				{"AA_"},
				{"AA__"},
			},
		},
		{
			name: "reserved words and main cannot be used",
			frames: []Frame{
				{"func", "main", "range"},
			},
			p2f: []int{0},
			want: [][]string{
				{"func_", "main_", "range__"},
			},
		},
		{
			name: "blank identifier _ cannot be used",
			frames: []Frame{
				{"_"},
			},
			p2f: []int{0},
			want: [][]string{
				{"__"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildNames(tt.frames, tt.p2f)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("buildNames() = %v, want %v", got, tt.want)
			}
		})
	}
}
