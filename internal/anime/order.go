package anime

// After i applications of go fix, the call in main moves to position
// k_i = (2^i - 1) mod n in the cycle. Each function body's call target is
// rewritten simultaneously, doubling the stride — that is the trick.

// animatable reports whether n frames will cycle forever.
// If n is a power of 2, the cycle stops when 2^i ≡ 0 (mod n).
func animatable(n int) bool {
	return n > 0 && n&(n-1) != 0
}

// visitedPositions returns visited cycle positions in order of first visit.
func visitedPositions(n int) []int {
	seen := make(map[int]bool, n)
	var visited []int
	for k := 0; !seen[k]; k = (2*k + 1) % n {
		seen[k] = true
		visited = append(visited, k)
	}
	return visited
}

// posToFrame assigns a frame to each cycle position.
// Placing frame i at the i-th visited position makes the animation proceed in file order.
// Unvisited positions get the remaining frames in order.
func posToFrame(n int) []int {
	assign := make([]int, n)
	for i := range assign {
		assign[i] = -1
	}
	visited := visitedPositions(n)
	for i, pos := range visited {
		assign[pos] = i
	}
	next := len(visited)
	for pos, f := range assign {
		if f == -1 {
			assign[pos] = next
			next++
		}
	}
	return assign
}

// UnshownFrames returns frame indices that will never be displayed.
func UnshownFrames(n int) []int {
	var unshown []int
	for i := len(visitedPositions(n)); i < n; i++ {
		unshown = append(unshown, i)
	}
	return unshown
}
