package anime

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// Frame is an ASCII art image split into lines.
type Frame []string

// LoadFrames reads sequentially numbered files 0.txt, 1.txt, ... under dir
// and validates that they are suitable animation frames.
func LoadFrames(dir string) ([]Frame, error) {
	var frames []Frame
	for i := 0; ; i++ {
		data, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("%d.txt", i)))
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return nil, err
		}
		frames = append(frames, parseFrame(data))
	}
	if len(frames) == 0 {
		return nil, fmt.Errorf("no 0.txt found in %s; prepare sequentially numbered ASCII art files", dir)
	}
	if err := validateFrames(frames); err != nil {
		return nil, err
	}
	return frames, nil
}

func parseFrame(data []byte) Frame {
	s := strings.ReplaceAll(string(data), "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	return Frame(strings.Split(s, "\n"))
}

func validateFrames(frames []Frame) error {
	rows, cols := len(frames[0]), len([]rune(frames[0][0]))
	for i, f := range frames {
		if len(f) != rows {
			return fmt.Errorf("row count of %d.txt (%d) does not match row count of 0.txt (%d)", i, len(f), rows)
		}
		for r, line := range f {
			runes := []rune(line)
			if len(runes) != cols {
				return fmt.Errorf("column count of row %d in %d.txt (%d) does not match expected %d", r+1, i, len(runes), cols)
			}
			for _, c := range runes {
				if c != '_' && !unicode.IsLetter(c) && !unicode.IsDigit(c) {
					return fmt.Errorf("invalid character %q on row %d of %d.txt; not usable as a function name", c, r+1, i)
				}
			}
			if len(runes) > 0 && unicode.IsDigit(runes[0]) {
				return fmt.Errorf("row %d of %d.txt starts with digit %q; identifiers cannot start with a digit", r+1, i, runes[0])
			}
		}
	}
	return nil
}
