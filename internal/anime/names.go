package anime

import (
	"go/token"
	"strings"
)

// buildNames assigns a function name for each (position, row) pair. names[pos][row].
// Appends row-index underscores to each line and adds more if there is a collision or a reserved word.
func buildNames(frames []Frame, p2f []int) [][]string {
	used := make(map[string]bool)
	names := make([][]string, len(frames))
	for pos := range frames {
		rows := frames[p2f[pos]]
		names[pos] = make([]string, len(rows))
		for r, line := range rows {
			name := line + strings.Repeat("_", r)
			for !callable(name) || used[name] {
				name += "_"
			}
			used[name] = true
			names[pos][r] = name
		}
	}
	return names
}

// callable reports whether name can be defined and called in package main.
// _ cannot be called; main and init are special and must be avoided.
func callable(name string) bool {
	return token.IsIdentifier(name) && name != "_" && name != "main" && name != "init"
}
