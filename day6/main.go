package main

import (
	"bufio"
	"io"
	"os"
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

type ConnectionGraph struct {
	edges map[int][]int
}

// We can assume a n*n square, so should be like:
// 4 nums have 2 conns.
// 4 * (n-2) nums have 3 conns.
// Rest have 4 conns.
// Then we solve constraints to see the middle?
// Maybe we can do this iteratively by constructing the out edges,
// Then filling in the next edges and throwing away the prevs until
// only 1 left at the center?
func parseConnectionGraph(r io.Reader) *ConnectionGraph {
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
	return &ConnectionGraph{edges: connGraph}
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
	bs := strings.Split(s, ",")
	for _, b := range bs {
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
	for k, v := range cg.edges {
		if len(v) == 2 {
			corner = k
			break
		}
	}
}

func part2() {}
