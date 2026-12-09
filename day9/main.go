package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func main() {
	partTest()
	part1()
	part2()
}

type TileType byte

const (
	TileObstructed TileType = '#'
	TileDamaged    TileType = '.'
	TileVertical   TileType = '|'
	TileHorizontal TileType = '-'
	TileDRCorner   TileType = 'F'
	TileDLCorner   TileType = '7'
	TileURCorner   TileType = 'L'
	TileULCorner   TileType = 'J'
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
	apply(i, j int, grid [][]byte) int
}

type Pred func(byte) bool

// Interior rules.
type interiorRule struct {
	place      TileType
	l, r, u, d Pred
}

func facesUp(b byte) bool {
	switch b {
	case byte(TileURCorner), byte(TileULCorner), byte(TileVertical):
		return true
	default:
		return false
	}
}

func facesDown(b byte) bool {
	switch b {
	case byte(TileDRCorner), byte(TileDLCorner), byte(TileVertical):
		return true
	default:
		return false
	}
}

func facesLeft(b byte) bool {
	switch b {
	case byte(TileDLCorner), byte(TileULCorner), byte(TileHorizontal):
		return true
	default:
		return false
	}
}

func facesRight(b byte) bool {
	switch b {
	case byte(TileDRCorner), byte(TileURCorner), byte(TileHorizontal):
		return true
	default:
		return false
	}
}

func isObstructed(b byte) bool {
	return b == byte(TileObstructed)
}

func isDamaged(b byte) bool {
	return b == byte(TileDamaged)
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

func cornerRules() []interiorRule {
	r := []interiorRule{
		// Constrained by 2 connections.
		{place: TileDLCorner, l: facesRight, d: facesUp},
		{place: TileDRCorner, r: facesLeft, d: facesUp},
		{place: TileULCorner, l: facesRight, u: facesDown},
		{place: TileURCorner, r: facesLeft, u: facesDown},
		// Constrained by single connection.
		{
			place: TileDLCorner,
			u:     and(not(isDamaged), or(isObstructed, not(facesDown))),
			r:     and(not(isDamaged), or(isObstructed, not(facesLeft))),
			d:     facesUp,
		},
		{
			place: TileDLCorner,
			u:     and(not(isDamaged), or(isObstructed, not(facesDown))),
			r:     and(not(isDamaged), or(isObstructed, not(facesLeft))),
			l:     facesRight,
		},
		{
			place: TileDRCorner,
			u:     and(not(isDamaged), or(isObstructed, not(facesDown))),
			l:     and(not(isDamaged), or(isObstructed, not(facesRight))),
			d:     facesUp,
		},
		{
			place: TileDRCorner,
			u:     and(not(isDamaged), or(isObstructed, not(facesDown))),
			l:     and(not(isDamaged), or(isObstructed, not(facesRight))),
			r:     facesLeft,
		},
		{
			place: TileULCorner,
			d:     and(not(isDamaged), or(isObstructed, not(facesUp))),
			r:     and(not(isDamaged), or(isObstructed, not(facesLeft))),
			u:     facesDown,
		},
		{
			place: TileULCorner,
			d:     and(not(isDamaged), or(isObstructed, not(facesUp))),
			r:     and(not(isDamaged), or(isObstructed, not(facesLeft))),
			l:     facesRight,
		},
		{
			place: TileURCorner,
			d:     and(not(isDamaged), or(isObstructed, not(facesUp))),
			l:     and(not(isDamaged), or(isObstructed, not(facesRight))),
			u:     facesDown,
		},
		{
			place: TileURCorner,
			d:     and(not(isDamaged), or(isObstructed, not(facesUp))),
			l:     and(not(isDamaged), or(isObstructed, not(facesRight))),
			r:     facesLeft,
		},
	}
	return r
}

func horizontalRules() []interiorRule {
	r := []interiorRule{
		{l: facesRight, r: facesLeft},
		// Constrained by single connection.
		{
			u: and(not(isDamaged), or(isObstructed, not(facesDown))),
			d: and(not(isDamaged), or(isObstructed, not(facesUp))),
			l: facesRight,
		},
		{
			u: and(not(isDamaged), or(isObstructed, not(facesDown))),
			d: and(not(isDamaged), or(isObstructed, not(facesUp))),
			r: facesLeft,
		},
	}
	for i := range r {
		r[i].place = TileHorizontal
	}
	return r
}

func verticalRules() []interiorRule {
	r := []interiorRule{
		{u: facesDown, d: facesUp},
		// Constrained by single connection.
		{
			l: and(not(isDamaged), or(isObstructed, not(facesRight))),
			r: and(not(isDamaged), or(isObstructed, not(facesLeft))),
			u: facesDown,
		},
		{
			l: and(not(isDamaged), or(isObstructed, not(facesRight))),
			r: and(not(isDamaged), or(isObstructed, not(facesLeft))),
			d: facesUp,
		},
	}
	for i := range r {
		r[i].place = TileVertical
	}
	return r
}

func edgeRules() []Rule {
	r := []Rule{}
	return r
}

func padding(rule interiorRule) (int, int, int, int) {
	l := 0
	if rule.l != nil {
		l = 1
	}
	r := 0
	if rule.r != nil {
		r = 1
	}
	u := 0
	if rule.u != nil {
		u = 1
	}
	d := 0
	if rule.d != nil {
		d = 1
	}

	return l, r, u, d
}

func calcTime(grid [][]byte) uint64 {
	var total uint64
	for i, row := range grid {
		for j, tile := range row {
			ms := tileMs[tile]
			if ms == 0 {
				continue
			}
			total += uint64(i+(1000*j)) * ms
		}
	}
	return total
}

// First, try iterative approach.
func solveGrid(grid [][]byte) [][]byte {
	interiorRules := append(cornerRules(), append(verticalRules(), horizontalRules()...)...)
	edgeRules := edgeRules()
	changed := 1
	for changed > 0 {
		changed = 0
		// Try edge rules.
		for _, rule := range edgeRules {
			for i := range grid {
				for j := range grid[0] {
					if grid[i][j] != byte(TileDamaged) {
						continue
					}
					changed += rule.apply(i, j, grid)
				}
			}
		}

		// Try interior rules.
		for _, rule := range interiorRules {
			lPad, rPad, uPad, dPad := padding(rule)
			for i := uPad; i < len(grid)-dPad; i++ {
				for j := lPad; j < len(grid[0])-rPad; j++ {
					if grid[i][j] != byte(TileDamaged) {
						continue
					}
					place := true
					if rule.l != nil {
						place = place && rule.l(grid[i][j-1])
					}
					if rule.r != nil {
						place = place && rule.r(grid[i][j+1])
					}
					if rule.u != nil {
						place = place && rule.u(grid[i-1][j])
					}
					if rule.d != nil {
						place = place && rule.d(grid[i+1][j])
					}
					if place {
						grid[i][j] = byte(rule.place)
						changed += 1
					}
				}
			}
		}
	}
	return grid
}

func solveRows(grid [][]byte) int {
	changed := 0
	for i := range grid {
		for j := 1; j < len(grid[0])-1; j++ {
			if grid[i][j] != byte(TileDamaged) {
				continue
			}
			if !facesRight(grid[i][j-1]) {
				continue
			}
			if !facesLeft(grid[i][j+1]) {
				continue
			}
			grid[i][j] = byte(TileHorizontal)
			changed += 1
		}
	}
	return changed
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

	solved := solveGrid(grid)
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

func part1() {}
func part2() {}
