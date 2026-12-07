package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	part1()
	part2()
}

type InstrType uint8

const (
	InstrInvalid InstrType = iota
	InstrAbsolute
	InstrOffset
	InstrBetween
)

type Instr struct {
	Type       InstrType
	ID         string
	PosX, PosY int
	RelA, RelB string
}

func parseLine(s string) Instr {
	parts := strings.Split(s, " ")
	instr := Instr{ID: parts[0]}

	// Remove ID and "is"
	parts = parts[2:]
	switch parts[0] {
	case "at":
		instr.Type = InstrAbsolute
		pos := strings.Split(parts[1], ",")
		x, err := strconv.Atoi(pos[0])
		if err != nil {
			panic(err)
		}
		y, err := strconv.Atoi(pos[1])
		if err != nil {
			panic(err)
		}
		instr.PosX = x
		instr.PosY = y
		return instr

	case "between":
		instr.Type = InstrBetween
		instr.RelA = parts[1]
		instr.RelB = parts[3]
		return instr

	default:
		instr.Type = InstrOffset
		instr.RelA = parts[2]
		pos := strings.Split(parts[0], ",")
		x, err := strconv.Atoi(pos[0])
		if err != nil {
			panic(err)
		}
		y, err := strconv.Atoi(pos[1])
		if err != nil {
			panic(err)
		}
		instr.PosX = x
		instr.PosY = y
		return instr

	}
}

// Stack overflow on part 2 :C
//func getPositionOld(idToInstrs map[string][]Instr, id string, cache map[string][2]int) [2]int {
//	if p, ok := cache[id]; ok {
//		return p
//	}
//
//	instrs := idToInstrs[id]
//	for _, instr := range instrs {
//		switch instr.Type {
//		case InstrAbsolute:
//			pos := [2]int{instr.PosX, instr.PosY}
//			cache[id] = pos
//			return pos
//
//		case InstrBetween:
//			posA := getPositionOld(idToInstrs, instr.RelA, cache)
//			posB := getPositionOld(idToInstrs, instr.RelB, cache)
//			pos := [2]int{(posA[0] + posB[0]) / 2, (posA[1] + posB[1]) / 2}
//			cache[id] = pos
//			return pos
//
//		// Chance that X offset Y is before Y is defined.
//		// Must also consider the inverse where X deines Y.
//		case InstrOffset:
//			//
//			posA := getPositionOld(idToInstrs, instr.RelA, cache)
//			pos := [2]int{posA[0] + instr.PosX, posA[1] + instr.PosY}
//			cache[id] = pos
//			return pos
//
//		default:
//			log.Printf("unknown instr type for ID=%q", id)
//			continue
//		}
//	}
//	log.Print(instrs)
//	panic("unreachable, but reached with id=" + id)
//}

func solve(constraints []Instr) map[string][2]int {
	idToIdx := make(map[string]int)
	idxToID := make([]string, 0)
	// Fill map and slice with idxs.
	for _, con := range constraints {
		if _, ok := idToIdx[con.ID]; !ok {
			idToIdx[con.ID] = len(idxToID)
			idxToID = append(idxToID, con.ID)
		}
		if _, ok := idToIdx[con.RelA]; con.RelA != "" && !ok {
			idToIdx[con.RelA] = len(idxToID)
			idxToID = append(idxToID, con.RelA)
		}
		if _, ok := idToIdx[con.RelB]; con.RelB != "" && !ok {
			idToIdx[con.RelB] = len(idxToID)
			idxToID = append(idxToID, con.RelB)
		}
	}

	// Build the rows of constraints into matrix form.
	n := len(idxToID)
	mat := make([][]float64, 0, len(constraints))
	for _, con := range constraints {
		// +2 for the x,y on the rhs.
		row := make([]float64, n+2)
		switch con.Type {
		case InstrAbsolute:
			row[idToIdx[con.ID]] = 1
			row[n] = float64(con.PosX)
			row[n+1] = float64(con.PosY)

		case InstrBetween:
			row[idToIdx[con.ID]] = 2
			row[idToIdx[con.RelA]] = -1
			row[idToIdx[con.RelB]] = -1

		case InstrOffset:
			row[idToIdx[con.ID]] = 1
			row[idToIdx[con.RelA]] = -1
			row[n] = float64(con.PosX)
			row[n+1] = float64(con.PosY)

		default:
			panic("unknown instr")
		}
		mat = append(mat, row)
	}

	// Gauss-Jordan elimination.
	const epsilon = 1e-9
	pivot := 0
	for col := 0; col < n && pivot < len(mat); col++ {
		best := pivot
		for r := pivot + 1; r < len(mat); r++ {
			if math.Abs(mat[r][col]) > math.Abs(mat[best][col]) {
				best = r
			}
		}
		if math.Abs(mat[best][col]) < epsilon {
			continue
		}
		mat[pivot], mat[best] = mat[best], mat[pivot]

		// Normalize.
		piv := mat[pivot][col]
		for c := col; c < n+2; c++ {
			mat[pivot][c] /= piv
		}

		// Eliminate.
		for r := 0; r < len(mat); r++ {
			if r == pivot {
				continue
			}
			factor := mat[r][col]
			if math.Abs(factor) < epsilon {
				continue
			}
			for c := col; c < n+2; c++ {
				mat[r][c] -= factor * mat[pivot][c]
			}
		}

		pivot += 1
	}

	// Collect into positions map like before.
	positions := make(map[string][2]int, n)
	for r := range pivot {
		// Find the leading 1 in this row.
		lead := -1
		for c := range n {
			if math.Abs(mat[r][c]) > epsilon {
				lead = c
				break
			}
		}
		if lead != -1 {
			positions[idxToID[lead]] = [2]int{
				int(math.Round(mat[r][n])),
				int(math.Round(mat[r][n+1])),
			}
		}
	}

	return positions
}

func part1() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// Collect all instructions by ID.
	scanner := bufio.NewScanner(f)
	constraints := make([]Instr, 0, 1024)
	for scanner.Scan() {
		line := scanner.Text()
		instr := parseLine(line)
		constraints = append(constraints, instr)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// Find position of shovel by recursion.
	positions := solve(constraints)
	pos := positions["SHOVEL"]
	fmt.Printf("Position of the SHOVEl is: (%d,%d)\n", pos[0], pos[1])
}

func part2() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// Collect all instructions by ID.
	scanner := bufio.NewScanner(f)
	constraints := make([]Instr, 0, 1024)
	for scanner.Scan() {
		line := scanner.Text()
		instr := parseLine(line)
		constraints = append(constraints, instr)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// Got luck in part one that SHOVEL was a non leaf node.
	// Now we need to build the full tree since X is a leaf node.
	positions := solve(constraints)
	pos := positions["X"]
	fmt.Printf("Position of the X is: (%d,%d)\n", pos[0], pos[1])
}
