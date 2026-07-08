package anime

import (
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	frames := []Frame{
		{"AAA", "aaa"},
		{"BBB", "bbb"},
		{"CCC", "ccc"},
	}
	src, err := Generate(frames)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	got := string(src)

	if !strings.Contains(got, "package main") {
		t.Errorf("source is missing package main declaration:\n%s", got)
	}
	// the directive must be directly above the function definition with no blank line
	if !strings.Contains(got, "//go:fix inline\nfunc") {
		t.Errorf("//go:fix inline is not directly attached to a function:\n%s", got)
	}
	// main calls each row of position 0 (= frame 0) in order
	if !strings.Contains(got, "func main() {\n\tAAA()\n\taaa_()\n}") {
		t.Errorf("main function calls differ from expected:\n%s", got)
	}
	// cyclic definition: frame 0 → frame 1 → frame 2 → frame 0
	for _, pair := range [][2]string{
		{"AAA", "BBB"}, {"BBB", "CCC"}, {"CCC", "AAA"},
		{"aaa_", "bbb_"}, {"bbb_", "ccc_"}, {"ccc_", "aaa_"},
	} {
		if !strings.Contains(got, "func "+pair[0]+"() {\n\t"+pair[1]+"()\n}") {
			t.Errorf("%s does not call %s:\n%s", pair[0], pair[1], got)
		}
	}
}

func TestGeneratePermutation(t *testing.T) {
	// for n=5, frame i is placed at position (2^i-1) mod 5
	frames := []Frame{{"AA"}, {"BB"}, {"CC"}, {"DD"}, {"EE"}}
	src, err := Generate(frames)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	got := string(src)

	// posToFrame(5) = [0,1,3,2,4]: positions 0,1,2,3,4 carry AA,BB,DD,CC,EE respectively
	// cycle in position order: AA→BB→DD→CC→EE→AA
	for _, pair := range [][2]string{
		{"AA", "BB"}, {"BB", "DD"}, {"DD", "CC"}, {"CC", "EE"}, {"EE", "AA"},
	} {
		if !strings.Contains(got, "func "+pair[0]+"() {\n\t"+pair[1]+"()\n}") {
			t.Errorf("%s does not call %s:\n%s", pair[0], pair[1], got)
		}
	}
}

func TestGenerateNotAnimatable(t *testing.T) {
	for _, n := range []int{1, 2, 4, 8} {
		frames := make([]Frame, n)
		for i := range frames {
			frames[i] = Frame{"OO"}
		}
		_, err := Generate(frames)
		if err == nil {
			t.Errorf("Generate() with %d frames: error = nil, want error", n)
			continue
		}
		if !strings.Contains(err.Error(), "animation") {
			t.Errorf("Generate() error = %q, want mentioning animation", err)
		}
	}
}
