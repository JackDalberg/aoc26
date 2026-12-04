package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"slices"
)

func main() {
	input1()
	input2()
}

type Robot struct {
	byteToIdx map[byte]int
	idx       int
	wrapCount int
}

func NewRobot() *Robot {
	r := &Robot{
		byteToIdx: map[byte]int{
			'r': 0,
			'o': 1,
			'y': 2,
			'g': 3,
			'b': 4,
			'v': 5,
		},
	}
	return r
}

func (r *Robot) NextStop(b byte) {
	nextIdx, ok := r.byteToIdx[b]
	if !ok {
		panic("unknown byte in instructions: " + string(b))
	}
	if nextIdx <= r.idx {
		r.wrapCount += 1
	}
	r.idx = nextIdx
}

func (r *Robot) DistanceTraveled() int {
	return r.idx + len(r.byteToIdx)*r.wrapCount
}

func input1() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	instructions, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}
	instructions = bytes.TrimSpace(instructions)

	r := NewRobot()
	for _, instr := range instructions {
		r.NextStop(instr)
	}
	fmt.Printf("Total distance traveled: %d\n", r.DistanceTraveled())
}

func input2() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	instructions, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}
	instructions = bytes.TrimSpace(instructions)

	// Now we want to sort "r..v..b..g..y..o.."
	// so just reverse the byteToIdx ranking
	r := NewRobot()
	slices.SortFunc(instructions, func(a, b byte) int {
		n := len(r.byteToIdx)
		va := (n - r.byteToIdx[a]) % n
		vb := (n - r.byteToIdx[b]) % n
		return va - vb
	})
	for _, instr := range instructions {
		r.NextStop(instr)
	}
	fmt.Printf("Total distance traveled: %d\n", r.DistanceTraveled())
}
