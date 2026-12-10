package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"log"
	"os"
	"slices"
)

func main() {
	part1()
	part2()
}

const (
	TilePath    = '.'
	TileCrystal = '#'
	TileRobot   = '@'
	TileShelter = 'S'
)

type Move struct {
	i, j int
	step int
}

type pos struct {
	i, j int
}

type Broadcast struct {
	robots []pos
	step   int
}

type BroadcastHeap struct {
	distMaps []map[pos]int
	buf      []Broadcast
	ends     []pos
}

var _ heap.Interface = (*BroadcastHeap)(nil)

func (b *BroadcastHeap) Less(i, j int) bool {
	iDist, jDist := 0, 0
	for idx, dm := range b.distMaps {
		iDist = max(iDist, dm[b.buf[i].robots[idx]])
		jDist = max(jDist, dm[b.buf[j].robots[idx]])
	}
	iBest := b.buf[i].step + iDist
	jBest := b.buf[j].step + jDist
	if iBest == jBest {
		return iDist < jDist
	}
	return iBest < jBest
}

func (b *BroadcastHeap) Swap(i, j int) {
	b.buf[i], b.buf[j] = b.buf[j], b.buf[i]
}

func (b *BroadcastHeap) Len() int {
	return len(b.buf)
}

func (b *BroadcastHeap) Push(x any) {
	broad := x.(Broadcast)
	b.buf = append(b.buf, broad)
}

func (b *BroadcastHeap) Pop() any {
	n := b.Len()
	broad := b.buf[n-1]
	b.buf = b.buf[:n-1]
	return broad
}

func (b *BroadcastHeap) endDist(idx int) int {
	maxDist := 0
	broad := b.buf[idx]
	for i, end := range b.ends {
		dist := max(broad.robots[i].i-end.i, end.i-broad.robots[i].i) + max(broad.robots[i].j-end.j, end.j-broad.robots[i].j)
		maxDist = max(maxDist, dist)
	}
	return maxDist
}

func (b *Broadcast) Key() string {
	k := ""
	for _, move := range b.robots {
		k = fmt.Sprintf("%s%d,%d:", k, move.i, move.j)
	}
	return k
}

func validMoves(m Move, grid [][]byte) []Move {
	valid := []Move{}
	if grid[m.i][m.j-1] == TilePath || grid[m.i][m.j-1] == TileShelter {
		valid = append(valid, Move{i: m.i, j: m.j - 1, step: m.step + 1})
	}
	if grid[m.i][m.j+1] == TilePath || grid[m.i][m.j+1] == TileShelter {
		valid = append(valid, Move{i: m.i, j: m.j + 1, step: m.step + 1})
	}
	if grid[m.i-1][m.j] == TilePath || grid[m.i-1][m.j] == TileShelter {
		valid = append(valid, Move{i: m.i - 1, j: m.j, step: m.step + 1})
	}
	if grid[m.i+1][m.j] == TilePath || grid[m.i+1][m.j] == TileShelter {
		valid = append(valid, Move{i: m.i + 1, j: m.j, step: m.step + 1})
	}
	return valid
}

func calcMinInstrs(grid [][]byte) int {
	// Find all starting and ending points.
	starts := [][2]int{}
	for i := range grid {
		for j := range grid[0] {
			if grid[i][j] == TileRobot {
				starts = append(starts, [2]int{i, j})
			}
		}
	}

	totalInstrs := 0
	// Bfs from each starting point.
Outer:
	for _, start := range starts {
		seen := make(map[[2]int]bool)
		queue := []Move{{i: start[0], j: start[1]}}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			// Found the end!
			if grid[cur.i][cur.j] == TileShelter {
				totalInstrs += cur.step
				continue Outer
			}
			// Already been here, can be shorter.
			if seen[[2]int{cur.i, cur.j}] {
				continue
			}
			seen[[2]int{cur.i, cur.j}] = true
			queue = append(queue, validMoves(cur, grid)...)
		}
		log.Fatalf("could not find shelter from i,j %d,%d", start[0], start[1])
	}

	return totalInstrs
}

func isBroadcastEnd(broadcast Broadcast, ends []pos) bool {
	if len(broadcast.robots) != len(ends) {
		log.Fatalf("invalid broadcast len %d with %d shelters", len(broadcast.robots), len(ends))
	}
	for _, pos := range broadcast.robots {
		if !slices.Contains(ends, pos) {
			return false
		}
	}
	return true
}

func validBroadcasts(b Broadcast, grid [][]byte) []Broadcast {
	valid := []Broadcast{}
	offsets := [4][2]int{{-1, 0}, {1, 0}, {0, 1}, {0, -1}}
	for _, off := range offsets {
		i, j := off[0], off[1]
		robots := []pos{}
		for _, p := range b.robots {
			if grid[p.i+i][p.j+j] == TileCrystal {
				robots = append(robots, p)
			} else {
				robots = append(robots, pos{i: p.i + i, j: p.j + j})
			}
		}
		valid = append(valid, Broadcast{robots: robots, step: b.step + 1})
	}
	return valid
}

func calcMinBroadcast(grid [][]byte) int {
	// Find all starting and ending points.
	starts := []pos{}
	ends := []pos{}
	for i := range grid {
		for j := range grid[0] {
			if grid[i][j] == TileRobot {
				starts = append(starts, pos{i, j})
			}
			if grid[i][j] == TileShelter {
				ends = append(ends, pos{i, j})
			}
		}
	}
	if len(starts) != len(ends) {
		log.Fatalf("have %d robots and %d shelters", len(starts), len(ends))
	}

	bfsDists := make([]map[pos]int, 0)
	// Calculate exact bfs distance from each shelter.
	for _, shelt := range ends {
		at := shelt
		bfsDist := make(map[pos]int)
		moveQ := []Move{{i: at.i, j: at.j}}
		for len(moveQ) > 0 {
			popped := moveQ[0]
			moveQ = moveQ[1:]
			if _, ok := bfsDist[pos{popped.i, popped.j}]; ok {
				continue
			}
			bfsDist[pos{popped.i, popped.j}] = popped.step
			for _, move := range validMoves(popped, grid) {
				moveQ = append(moveQ, Move{move.i, move.j, popped.step + 1})
			}
		}
		bfsDists = append(bfsDists, bfsDist)
	}

	// Bfs from each starting point.
	costSoFar := make(map[string]int)
	h := BroadcastHeap{distMaps: bfsDists, ends: ends}
	first := Broadcast{robots: slices.Clone(starts)}
	costSoFar[first.Key()] = 0
	heap.Push(&h, first)
	for h.Len() > 0 {
		cur := heap.Pop(&h).(Broadcast)
		// Found the end!
		if isBroadcastEnd(cur, ends) {
			return cur.step
		}
		// Already been here, can be shorter.
		key := cur.Key()
		if steps, ok := costSoFar[key]; ok && steps < cur.step {
			continue
		}
		costSoFar[key] = cur.step
		for _, br := range validBroadcasts(cur, grid) {
			if steps, ok := costSoFar[br.Key()]; ok && steps <= br.step {
				continue
			}
			costSoFar[br.Key()] = br.step
			heap.Push(&h, br)
		}
	}
	log.Fatalf("could not find shelters")
	return -1
}

func part1() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	grids := make([][][]byte, 1, 10)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			grids = append(grids, [][]byte{})
			continue
		}
		n := len(grids)
		grids[n-1] = append(grids[n-1], slices.Clone(line))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	total := 1
	for _, grid := range grids {
		total *= calcMinInstrs(grid)
	}
	fmt.Printf("Product of minimum number of instructions: %d\n", total)
}

func part2() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	grids := make([][][]byte, 1, 10)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			grids = append(grids, [][]byte{})
			continue
		}
		n := len(grids)
		grids[n-1] = append(grids[n-1], slices.Clone(line))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	total := 1
	for _, grid := range grids {
		total *= calcMinBroadcast(grid)
	}
	fmt.Printf("Product of minimum number of broadcasts: %d\n", total)
}
