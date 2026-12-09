package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
)

func main() {
	partTest()
	part1()
	part2()
}

const (
	TileObstructed = '#'
	TileDamaged    = '.'
	TileVertical   = '|'
	TileHorizontal = '-'
	TileDRCorner   = 'F'
	TileDLCorner   = '7'
	TileURCorner   = 'L'
	TileULCorner   = 'J'
)

var tileMs = map[byte]uint64{
	'#': 0,
	'.': 0,
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

type Rule interface {
	apply(i, j int, grid [][]byte) (changed bool)
}

type (
	Pred    func(byte) bool
	PosPred func(i, j int, grid [][]byte) bool
)

// neighborRule uses relative neighbors only.
type neighborRule struct {
	replace        byte
	l, r, u, d     Pred
	ul, dl, ur, dr Pred
}

// posRule uses position explicitly.
type posRule struct {
	// p must check it own bounds.
	pred PosPred
}

func (p *posRule) apply(i, j int, grid [][]byte) bool {
	return p.pred(i, j, grid)
}

func (n *neighborRule) apply(i, j int, grid [][]byte) bool {
	change := true
	if n.l != nil {
		change = change && n.l(grid[i][j-1])
	}
	if n.r != nil {
		change = change && n.r(grid[i][j+1])
	}
	if n.u != nil {
		change = change && n.u(grid[i-1][j])
	}
	if n.d != nil {
		change = change && n.d(grid[i+1][j])
	}
	if change {
		grid[i][j] = n.replace
		return true
	}
	return false
}

func (n *neighborRule) padding() (int, int, int, int) {
	l := 0
	if n.l != nil || n.dl != nil || n.ul != nil {
		l = 1
	}
	r := 0
	if n.r != nil || n.dr != nil || n.ur != nil {
		r = 1
	}
	u := 0
	if n.u != nil || n.ur != nil || n.ul != nil {
		u = 1
	}
	d := 0
	if n.d != nil || n.dr != nil || n.dl != nil {
		d = 1
	}
	return l, r, u, d
}

func facesUp(b byte) bool {
	switch b {
	case TileURCorner, TileULCorner, TileVertical:
		return true
	default:
		return false
	}
}

func facesDown(b byte) bool {
	switch b {
	case TileDRCorner, TileDLCorner, TileVertical:
		return true
	default:
		return false
	}
}

func facesLeft(b byte) bool {
	switch b {
	case TileDLCorner, TileULCorner, TileHorizontal:
		return true
	default:
		return false
	}
}

func facesRight(b byte) bool {
	switch b {
	case TileDRCorner, TileURCorner, TileHorizontal:
		return true
	default:
		return false
	}
}

func isObstructed(b byte) bool {
	return b == TileObstructed
}

func isDamaged(b byte) bool {
	return b == TileDamaged
}

func or(op1, op2 Pred) Pred {
	return func(b byte) bool {
		return op1(b) || op2(b)
	}
}

func not(op Pred) Pred {
	return func(b byte) bool {
		return !op(b)
	}
}

func and(op1, op2 Pred) Pred {
	return func(b byte) bool {
		return op1(b) && op2(b)
	}
}

func cornerRules() []neighborRule {
	r := []neighborRule{
		// Constrained by 2 connections.
		{replace: TileDLCorner, l: facesRight, d: facesUp},
		{replace: TileDRCorner, r: facesLeft, d: facesUp},
		{replace: TileULCorner, l: facesRight, u: facesDown},
		{replace: TileURCorner, r: facesLeft, u: facesDown},
		// Constrained by single connection.
		{
			replace: TileDLCorner,
			u:       and(not(isDamaged), or(isObstructed, not(facesDown))),
			r:       and(not(isDamaged), or(isObstructed, not(facesLeft))),
		},
		{
			replace: TileDRCorner,
			u:       and(not(isDamaged), or(isObstructed, not(facesDown))),
			l:       and(not(isDamaged), or(isObstructed, not(facesRight))),
		},
		{
			replace: TileULCorner,
			d:       and(not(isDamaged), or(isObstructed, not(facesUp))),
			r:       and(not(isDamaged), or(isObstructed, not(facesLeft))),
		},
		{
			replace: TileURCorner,
			d:       and(not(isDamaged), or(isObstructed, not(facesUp))),
			l:       and(not(isDamaged), or(isObstructed, not(facesRight))),
		},
	}
	return r
}

func horizontalRules() []neighborRule {
	r := []neighborRule{
		{l: facesRight, r: facesLeft},
		// Constrained by single connection.
		{
			u: and(not(isDamaged), or(isObstructed, not(facesDown))),
			d: and(not(isDamaged), or(isObstructed, not(facesUp))),
		},
	}
	for i := range r {
		r[i].replace = TileHorizontal
	}
	return r
}

func verticalRules() []neighborRule {
	r := []neighborRule{
		{u: facesDown, d: facesUp},
		// Constrained by single connection.
		{
			l: and(not(isDamaged), or(isObstructed, not(facesRight))),
			r: and(not(isDamaged), or(isObstructed, not(facesLeft))),
		},
	}
	for i := range r {
		r[i].replace = TileVertical
	}
	return r
}

func edgeRules() []posRule {
	r := []posRule{
		// Place corner if on edge and blocked along from a direction.
		{pred: func(i, j int, grid [][]byte) bool {
			if i == 0 {
				// Abs corners.
				if j == 0 {
					grid[i][j] = TileDRCorner
					return true
				}
				if j == len(grid[0])-1 {
					grid[i][j] = TileDLCorner
					return true
				}
				// Relative corner.
				if and(not(isDamaged), or(isObstructed, not(facesLeft)))(grid[i][j+1]) {
					grid[i][j] = TileDLCorner
					return true
				}
				if and(not(isDamaged), or(isObstructed, not(facesRight)))(grid[i][j-1]) {
					grid[i][j] = TileDRCorner
					return true
				}
				// Must follow edge.
				if and(not(isDamaged), or(isObstructed, not(facesUp)))(grid[i+1][j]) {
					grid[i][j] = TileHorizontal
					return true
				}
			}
			if i == len(grid)-1 {
				// Abs corners.
				if j == 0 {
					grid[i][j] = TileURCorner
					return true
				}
				if j == len(grid[0])-1 {
					grid[i][j] = TileULCorner
					return true
				}
				// Relative corner.
				if and(not(isDamaged), or(isObstructed, not(facesLeft)))(grid[i][j+1]) {
					grid[i][j] = TileULCorner
					return true
				}
				if and(not(isDamaged), or(isObstructed, not(facesRight)))(grid[i][j-1]) {
					grid[i][j] = TileURCorner
					return true
				}
				// Must follow edge.
				if and(not(isDamaged), or(isObstructed, not(facesDown)))(grid[i-1][j]) {
					grid[i][j] = TileHorizontal
					return true
				}
			}
			if j == 0 {
				// Relative corner.
				if and(not(isDamaged), or(isObstructed, not(facesDown)))(grid[i-1][j]) {
					grid[i][j] = TileDRCorner
					return true
				}
				if and(not(isDamaged), or(isObstructed, not(facesUp)))(grid[i+1][j]) {
					grid[i][j] = TileURCorner
					return true
				}
				// Must follow edge.
				if and(not(isDamaged), or(isObstructed, not(facesLeft)))(grid[i][j+1]) {
					grid[i][j] = TileVertical
					return true
				}
			}
			if j == len(grid[0])-1 {
				// Relative corner.
				if and(not(isDamaged), or(isObstructed, not(facesDown)))(grid[i-1][j]) {
					grid[i][j] = TileDLCorner
					return true
				}
				if and(not(isDamaged), or(isObstructed, not(facesUp)))(grid[i+1][j]) {
					grid[i][j] = TileULCorner
					return true
				}
				// Must follow edge.
				if and(not(isDamaged), or(isObstructed, not(facesRight)))(grid[i][j-1]) {
					grid[i][j] = TileVertical
					return true
				}
			}
			return false
		}},
	}
	return r
}

// First, try iterative approach.
func solveGrid(grid [][]byte) [][]byte {
	interiorRules := append(cornerRules(), append(verticalRules(), horizontalRules()...)...)
	edgeRules := edgeRules()
	changed := true
	for changed {
		changed = false
		// Try edge rules.
		for _, rule := range edgeRules {
			for i := range grid {
				for j := range grid[0] {
					if grid[i][j] != byte(TileDamaged) {
						continue
					}
					changed = changed || rule.apply(i, j, grid)
				}
			}
		}

		// Try interior rules.
		for _, rule := range interiorRules {
			lPad, rPad, uPad, dPad := rule.padding()
			for i := uPad; i < len(grid)-dPad; i++ {
				for j := lPad; j < len(grid[0])-rPad; j++ {
					if grid[i][j] != byte(TileDamaged) {
						continue
					}
					changed = changed || rule.apply(i, j, grid)
				}
			}
		}
	}
	return grid
}

func validTile(tile byte, i, j int, grid [][]byte) bool {
	// Inbounds check.
	left := j-1 >= 0
	right := j+1 < len(grid[0])
	down := i+1 < len(grid)
	up := i-1 >= 0

	// Catchall conditionals.
	other := true
	switch tile {
	case TileHorizontal:
		if left && right {
			if up {
				other = other && not(facesDown)(grid[i-1][j])
			}
			if down {
				other = other && not(facesUp)(grid[i+1][j])
			}
			return other && or(isDamaged, facesRight)(grid[i][j-1]) && or(isDamaged, facesLeft)(grid[i][j+1])
		}
	case TileVertical:
		if up && down {
			if left {
				other = other && not(facesRight)(grid[i][j-1])
			}
			if right {
				other = other && not(facesLeft)(grid[i][j+1])
			}
			return other && or(isDamaged, facesDown)(grid[i-1][j]) && or(isDamaged, facesUp)(grid[i+1][j])
		}
	case TileDLCorner:
		if down && left {
			if right {
				other = other && not(facesLeft)(grid[i][j+1])
			}
			if up {
				other = other && not(facesDown)(grid[i-1][j])
			}
			return other && or(isDamaged, facesRight)(grid[i][j-1]) && or(isDamaged, facesUp)(grid[i+1][j])
		}
	case TileDRCorner:
		if down && right {
			if left {
				other = other && not(facesRight)(grid[i][j-1])
			}
			if up {
				other = other && not(facesDown)(grid[i-1][j])
			}
			return other && or(isDamaged, facesLeft)(grid[i][j+1]) && or(isDamaged, facesUp)(grid[i+1][j])
		}
	case TileULCorner:
		if up && left {
			if right {
				other = other && not(facesLeft)(grid[i][j+1])
			}
			if down {
				other = other && not(facesUp)(grid[i+1][j])
			}
			return other && or(isDamaged, facesRight)(grid[i][j-1]) && or(isDamaged, facesDown)(grid[i-1][j])
		}
	case TileURCorner:
		if up && right {
			if left {
				other = other && not(facesRight)(grid[i][j-1])
			}
			if down {
				other = other && not(facesUp)(grid[i+1][j])
			}
			return other && or(isDamaged, facesLeft)(grid[i][j+1]) && or(isDamaged, facesDown)(grid[i-1][j])
		}
	}
	return false
}

func fillGrid(grid [][]byte) [][]byte {
	// Get to solved state from part 1.
	solved := solveGrid(grid)

	possibleTiles := []byte{TileHorizontal, TileVertical, TileDLCorner, TileDRCorner, TileULCorner, TileURCorner}
	placedTile := make(map[int]int, 256)
	idxHistory := make([]int, 0, 256)
	idx := 0
	n, m := len(grid), len(grid[0])
	for idx < n*m {
		// Find next candidate.
		for idx < n*m && solved[idx/m][idx%m] != TileDamaged {
			idx += 1
		}

		if idx >= n*m {
			continue
		}

		tileIdx := 0
		if i, ok := placedTile[idx]; ok {
			tileIdx = i + 1
		}
		for tileIdx < len(possibleTiles) {
			// Add to idx history if valid.
			if validTile(possibleTiles[tileIdx], idx/m, idx%m, solved) {
				solved[idx/m][idx%m] = possibleTiles[tileIdx]
				if isSmallLooped(idx/m, idx%m, solved) {
					solved[idx/m][idx%m] = TileDamaged
					tileIdx += 1
					continue
				}
				placedTile[idx] = tileIdx
				idxHistory = append(idxHistory, idx)
				break
			}
			tileIdx += 1
		}

		// If no valid move found, pop from history and delete the trys from tileIdx.
		if tileIdx >= len(possibleTiles) {
			if len(idxHistory) == 0 {
				log.Fatalf("Got here :/\ni: %d j: %d", idx/m, idx%m)
			}

			popped := idxHistory[len(idxHistory)-1]
			idxHistory = idxHistory[:len(idxHistory)-1]
			delete(placedTile, idx)
			// Reset tile.
			solved[popped/m][popped%m] = TileDamaged
			idx = popped
			continue
		}

	}
	return solved
}

// Rertuns true is forms a loop smaller than the entire grid.
func isSmallLooped(i, j int, grid [][]byte) bool {
	// Set lastMove to any valid direction.
	lastMove := ' ' // 'l', 'r', 'u', 'd'
	switch grid[i][j] {
	case TileDLCorner, TileULCorner, TileHorizontal:
		lastMove = 'r'
	case TileURCorner, TileVertical:
		lastMove = 'd'
	case TileDRCorner:
		lastMove = 'l'
	}

	seen := make(map[int]bool)
	n, m := len(grid), len(grid[0])
	moves := 0
	for 0 <= i && i < n && 0 <= j && j < m && !seen[i*m+j] {
		moves += 1
		seen[i*m+j] = true
		// Incomplete or ran into wall.
		if grid[i][j] == TileDamaged || grid[i][j] == TileObstructed {
			return false
		}
		switch lastMove {
		case 'r':
			switch grid[i][j] {
			case TileHorizontal:
				j += 1
			case TileDLCorner:
				i += 1
				lastMove = 'd'
			case TileULCorner:
				i -= 1
				lastMove = 'u'
			default:
				return false
			}

		case 'l':
			switch grid[i][j] {
			case TileHorizontal:
				j -= 1
			case TileDRCorner:
				i += 1
				lastMove = 'd'
			case TileURCorner:
				i -= 1
				lastMove = 'u'
			default:
				return false
			}

		case 'd':
			switch grid[i][j] {
			case TileVertical:
				i += 1
			case TileULCorner:
				j -= 1
				lastMove = 'l'
			case TileURCorner:
				j += 1
				lastMove = 'r'
			default:
				return false
			}

		case 'u':
			switch grid[i][j] {
			case TileVertical:
				i -= 1
			case TileDLCorner:
				j -= 1
				lastMove = 'l'
			case TileDRCorner:
				j += 1
				lastMove = 'r'
			default:
				return false
			}
		}
	}
	// Made a loop, so check size.
	// Also need to consider obstacles... duh.
	obstructed := 0
	for i := range grid {
		for j := range grid[0] {
			if grid[i][j] == TileObstructed {
				obstructed += 1
			}
		}
	}
	return moves < n*m-obstructed
}

func calcTime(grid [][]byte) uint64 {
	var total uint64
	for i, row := range grid {
		for j, tile := range row {
			ms := tileMs[tile]
			if ms == 0 {
				continue
			}
			total += uint64(1+i+(1000*j)) * ms
		}
	}
	return total
}

func partTest() {
	f, err := os.Open("input_test.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	grid := make([][]byte, 0, 256)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		byteLine := scanner.Bytes()
		grid = append(grid, slices.Clone(byteLine))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	solved := fillGrid(grid)
	time := calcTime(solved)
	fmt.Printf("Total time to print solved grid: %d\n", time)
	fmt.Printf("Diff:     \tMine:     \tTrue:\n")
	trueGrid := []byte(`F7F-.....7|||F..|L....||FJL-.....LJF-..JL..7#L..-7F..JF-.F7||F7#L..||||||F...JLJ||||..---7LJLJL----J`)
	for i := range grid {
		diff := make([]byte, len(grid[0]))
		for j := range grid[0] {
			if grid[i][j] != trueGrid[j+i*len(grid[0])] {
				diff[j] = trueGrid[j+i*len(grid[0])]
			} else {
				diff[j] = '*'
			}
		}
		fmt.Printf("%s\t%s\t%s\n", diff, grid[i], trueGrid[i*len(grid[0]):(i+1)*len(grid[0])])
	}
}

func part1() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	grid := make([][]byte, 0, 256)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		byteLine := scanner.Bytes()
		grid = append(grid, slices.Clone(byteLine))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	solved := solveGrid(grid)
	time := calcTime(solved)
	fmt.Printf("Total time to print solved grid: %d\n", time)
}

func part2() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	grid := make([][]byte, 0, 256)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		byteLine := scanner.Bytes()
		grid = append(grid, slices.Clone(byteLine))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	solved := fillGrid(grid)
	time := calcTime(solved)
	fmt.Printf("Total time to print filled grid: %d\n", time)
}
