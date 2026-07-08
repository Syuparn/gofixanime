// gofixanime generates cyclic //go:fix inline definitions from sequentially numbered ASCII art
// and builds a main.go that animates on each go fix ./... run.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/syuparn/gofixanime/internal/anime"
)

func main() {
	out := flag.String("o", "main.go", "output path for the generated Go file")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: gofixanime [-o main.go] <ascii-art-directory>")
		fmt.Fprintln(os.Stderr, "Prepare sequentially numbered files 0.txt, 1.txt, ... in the directory.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	frames, err := anime.LoadFrames(flag.Arg(0))
	if err != nil {
		fatal(err)
	}
	src, err := anime.Generate(frames)
	if err != nil {
		fatal(err)
	}
	if unshown := anime.UnshownFrames(len(frames)); len(unshown) != 0 {
		fmt.Fprintf(os.Stderr,
			"Warning: frames %v are outside the go fix cycle and will never be displayed\n", unshown)
	}
	if err := os.WriteFile(*out, src, 0o644); err != nil {
		fatal(err)
	}
	fmt.Fprintf(os.Stderr, "Generated %s. Run go fix ./... to enjoy the animation\n", *out)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
