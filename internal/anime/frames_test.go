package anime

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeFrames(t *testing.T, contents ...string) string {
	t.Helper()
	dir := t.TempDir()
	for i, c := range contents {
		path := filepath.Join(dir, itoa(i)+".txt")
		if err := os.WriteFile(path, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func itoa(i int) string {
	return string(rune('0' + i))
}

func TestLoadFrames(t *testing.T) {
	dir := writeFrames(t,
		"_O_\nO_O\n",
		"OOO\n___\n",
		"O_O\n_O_\n",
	)
	got, err := LoadFrames(dir)
	if err != nil {
		t.Fatalf("LoadFrames() error = %v", err)
	}
	want := []Frame{
		{"_O_", "O_O"},
		{"OOO", "___"},
		{"O_O", "_O_"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LoadFrames() = %v, want %v", got, want)
	}
}

func TestLoadFramesCRLF(t *testing.T) {
	dir := writeFrames(t, "_O_\r\nO_O\r\n", "OOO\r\n___\r\n", "O_O\r\n_O_\r\n")
	got, err := LoadFrames(dir)
	if err != nil {
		t.Fatalf("LoadFrames() error = %v", err)
	}
	if want := (Frame{"_O_", "O_O"}); !reflect.DeepEqual(got[0], want) {
		t.Errorf("LoadFrames()[0] = %v, want %v", got[0], want)
	}
}

func TestLoadFramesErrors(t *testing.T) {
	tests := []struct {
		name    string
		frames  []string
		wantErr string
	}{
		{
			name:    "mismatched row count",
			frames:  []string{"_O_\nO_O\n", "OOO\n"},
			wantErr: "row count",
		},
		{
			name:    "mismatched column count",
			frames:  []string{"_O_\nO_O\n", "OOOO\n____\n"},
			wantErr: "column count",
		},
		{
			name:    "mismatched column count within a single file",
			frames:  []string{"_O_\nO_O_\n", "_O_\nO_O_\n"},
			wantErr: "column count",
		},
		{
			name:    "character not valid in an identifier",
			frames:  []string{"* *\n***\n", "***\n* *\n"},
			wantErr: "invalid character",
		},
		{
			name:    "space is not a valid identifier character",
			frames:  []string{"O O\nOOO\n", "OOO\nO O\n"},
			wantErr: "invalid character",
		},
		{
			name:    "leading digit cannot start an identifier",
			frames:  []string{"1OO\nOOO\n", "OOO\n1OO\n"},
			wantErr: "digit",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeFrames(t, tt.frames...)
			_, err := LoadFrames(dir)
			if err == nil {
				t.Fatal("LoadFrames() error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("LoadFrames() error = %q, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadFramesEmptyDir(t *testing.T) {
	if _, err := LoadFrames(t.TempDir()); err == nil {
		t.Fatal("LoadFrames() error = nil, want error")
	}
}

func TestLoadFramesMissingDir(t *testing.T) {
	if _, err := LoadFrames(filepath.Join(t.TempDir(), "nothing")); err == nil {
		t.Fatal("LoadFrames() error = nil, want error")
	}
}
