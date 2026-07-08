package anime

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestE2EGoFix applies go fix to the generated code and verifies frames are displayed in file order.
func TestE2EGoFix(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go command not found")
	}

	frames := []Frame{{"AAAAA"}, {"BBBBB"}, {"CCCCC"}, {"DDDDD"}, {"EEEEE"}}
	src, err := Generate(frames)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	dir := t.TempDir()
	mainPath := filepath.Join(dir, "main.go")
	if err := os.WriteFile(mainPath, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module fixanime\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	runGo := func(args ...string) {
		t.Helper()
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}

	// verify the generated code compiles
	runGo("build", "./...")

	// for n=5 the display sequence is frame 0,1,2,3, 0,1,2,3, ...
	// (position 4's frame 4 is never displayed)
	wantSeq := []string{"AAAAA", "BBBBB", "CCCCC", "DDDDD", "AAAAA", "BBBBB"}
	for i, want := range wantSeq {
		if i > 0 {
			runGo("fix", "./...")
		}
		if got := firstMainCall(t, mainPath); got != want {
			t.Fatalf("after fix #%d: main displayed %q, want %q", i, got, want)
		}
	}
}

// firstMainCall returns the name of the first call in main's body.
func firstMainCall(t *testing.T, path string) string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "main" {
			continue
		}
		expr, ok := fn.Body.List[0].(*ast.ExprStmt)
		if !ok {
			t.Fatal("first statement in main is not a call expression")
		}
		call := expr.X.(*ast.CallExpr)
		return call.Fun.(*ast.Ident).Name
	}
	t.Fatal("main function not found")
	return ""
}
