# gofixanime

A go fix animation tool.

Generates cyclic `//go:fix inline` definitions from sequentially numbered ASCII art files
and builds a `main.go` whose source code animates every time you run `go fix ./...`.

## How it works

When functions with `//go:fix inline` are defined in a cycle, each `go fix ./...` run
replaces calls by inlining, advancing through the cycle continuously.

```go
//go:fix inline
func A0() { A1() }

//go:fix inline
func A1() { A2() }

// ...

//go:fix inline
func A4() { A0() }

func main() {
    A0() // cycles A1 → A3 → A2 → A0 → ... with each go fix run
}
```

Here is the trick: `go fix` rewrites both the function body calls simultaneously, so after
i applications the call target in main moves to position **k = (2^i − 1) mod n** in the
cycle. gofixanime places frame i at position (2^i − 1) mod n so the animation proceeds
in file order.

- If n is a power of 2, the cycle stops when 2^i ≡ 0 (mod n), so such frame counts are
  rejected with an error.
- Visited positions are determined by residue classes of 2, so some frames may never be
  displayed (a warning is printed at generation time).
  Choose a prime for which 2 is a primitive root (5, 11, 13, ...) to show all but the
  last frame.

ASCII art is split line by line; trailing `_` characters equal to the line index are
appended to avoid function name collisions.

## Usage

```console
$ ls examples/gofixanime
0.txt  1.txt  2.txt ... 10.txt   # sequentially numbered ASCII art (all same rows and columns)

$ go run . examples/gofixanime
Generated main.go. Run go fix ./... to enjoy the animation.
```

Place the generated `main.go` in any module and repeat `go fix ./...` to watch characters
animate inside the main function:

```go
func main() {
    _OOO_()      // ← "g" ASCII art
    O_____()     //   (changes to o, f, i, x, a, n, i, m, e with each go fix run)
    O_OO___()
    O___O___()
    _OOO_____()
}
```

### Options

- `-o <path>`: output path (default: `main.go`)

## Constraints

- Only characters valid in Go identifiers (alphanumeric, `_`, and Unicode letters) may
  appear in the ASCII art. Use `_` to represent spaces.
- Do not start a line with a digit.
- All frames must have the same number of rows and columns.
- Frame counts that are a power of 2 (1, 2, 4, 8, ...) cause the animation to stop and
  are rejected with an error.
