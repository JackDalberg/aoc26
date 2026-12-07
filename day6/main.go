package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	part1()
	part2()
}

type Connection struct {
	A  int
	Bs []int
}

// We can assume a n*n square, so should be like:
// 4 nums have 2 conns.
// 4 * (n-2) nums have 3 conns.
// Rest have 4 conns.
// Then we solve constraints to see the middle?
// Maybe we can do this iteratively by constructing the out edges,
// Then filling in the next edges and throwing away the prevs until
// only 1 left at the center?
func parseConnectionGraph(r io.Reader) map[int][]int {
	connGraph := make(map[int][]int)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		conn := parseConnectionLine(line)
		for _, b := range conn.Bs {
			connGraph[conn.A] = append(connGraph[conn.A], b)
			connGraph[b] = append(connGraph[b], conn.A)
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return connGraph
}

func parseConnectionLine(s string) Connection {
	var conn Connection
	dashIdx := strings.Index(s, "-")
	first, err := strconv.Atoi(s[:dashIdx])
	if err != nil {
		panic(err)
	}
	conn.A = first

	s = s[dashIdx+1:]
	for b := range strings.SplitSeq(s, ",") {
		num, err := strconv.Atoi(b)
		if err != nil {
			panic(err)
		}
		conn.Bs = append(conn.Bs, num)
	}
	return conn
}

func part1() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	cg := parseConnectionGraph(f)
	// Find corner.
	var corner int
	for k, v := range cg {
		if len(v) == 2 {
			corner = k
			break
		}
	}

	n2 := len(cg)
	n := int(math.Sqrt(float64(n2)))
	square := make([][]int, n)
	seen := make(map[int]bool)

	square[0] = append(square[0], corner)
	seen[corner] = true
	leadingEdge := []int{corner}
	count := 1
	for len(leadingEdge) > 0 {
		nextEdge := make([]int, 0, len(leadingEdge))
		for _, node := range leadingEdge {
			conns := cg[node]

			// Need to make decision on which is next at edge.
			if len(conns) == 3 {
				// Find other unseen node that has only 2/3 connections.
				for _, conn := range conns {
					if seen[conn] {
						continue
					}
					if len(cg[conn]) <= 3 {
						nextEdge = append(nextEdge, conn)
						seen[conn] = true
					}
				}
				// Then add other nodes if needed in normal loop.
			}

			// No decicion needed since interior and corners are fully decided by edge.
			for _, conn := range conns {
				if seen[conn] {
					continue
				}
				seen[conn] = true
				nextEdge = append(nextEdge, conn)
			}
		}

		for i, node := range nextEdge {
			idx := i + max(count-n, 0)
			square[idx] = append(square[idx], node)
		}

		leadingEdge = nextEdge
		count += 1
	}
	fmt.Printf("ID exactly in the middle is: %d\n", square[n/2][n/2])
}

func part2() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	cg := parseConnectionGraph(f)
	// Find corner.
	var corner int
	for k, v := range cg {
		if len(v) == 2 {
			corner = k
			break
		}
	}

	n2 := len(cg)
	n := int(math.Sqrt(float64(n2)))
	square := make([][]int, n)
	seen := make(map[int]bool)

	square[0] = append(square[0], corner)
	seen[corner] = true
	leadingEdge := []int{corner}
	count := 1
	for len(leadingEdge) > 0 {
		nextEdge := make([]int, 0, len(leadingEdge))
		for _, node := range leadingEdge {
			conns := cg[node]

			// Need to make decision on which is next at edge.
			if len(conns) == 3 {
				// Find other unseen node that has only 2/3 connections.
				for _, conn := range conns {
					if seen[conn] {
						continue
					}
					if len(cg[conn]) <= 3 {
						nextEdge = append(nextEdge, conn)
						seen[conn] = true
					}
				}
				// Then add other nodes if needed in normal loop.
			}

			// No decicion needed since interior and corners are fully decided by edge.
			for _, conn := range conns {
				if seen[conn] {
					continue
				}
				seen[conn] = true
				nextEdge = append(nextEdge, conn)
			}
		}

		for i, node := range nextEdge {
			idx := i + max(count-(n-1), 0)
			square[idx] = append(square[idx], node)
		}

		leadingEdge = nextEdge
		count += 1
	}

	// Now fix ids:
	// 1(i,j) -> 47,30
	// 2(i,j) -> 29,59
	// 3(i,j) -> 56,35
	// Where is light 2026?

	// Positions of 1, 2, 3, and 2026 currently.
	nums := [...]int{1, 2, 3, 2026}
	positions := make([][2]int, 4)
	for i, row := range square {
		for pos, num := range nums {
			j := slices.Index(row, num)
			if j < 0 {
				continue
			}
			positions[pos] = [2]int{i, j}
		}
	}

	// Now rearrange.
	// Swap x-y until 1x is 18 from 2x.
	if max(positions[0][0]-positions[1][0], positions[1][0]-positions[0][0]) != 18 {
		for i, pos := range positions {
			positions[i] = [2]int{pos[1], pos[0]}
		}
	}
	// Flip x if 1x < 2x.
	if positions[0][0] < positions[1][0] {
		for i, pos := range positions {
			positions[i] = [2]int{n - pos[0], pos[1]}
		}
	}
	// Flip y if 1y > 2y.
	if positions[0][1] > positions[1][1] {
		for i, pos := range positions {
			positions[i] = [2]int{pos[0], n - pos[1]}
		}
	}
	// Move to fixed positions.
	dx, dy := 47-positions[0][0], 30-positions[0][1]
	for i, pos := range positions {
		positions[i] = [2]int{pos[0] + dx, pos[1] + dy}
	}

	fmt.Println("Final positions:")
	for i := range nums {
		fmt.Printf("\t%d: %d,%d\n", nums[i], positions[i][0], positions[i][1])
	}
}
