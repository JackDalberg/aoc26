package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	input1()
	input2()
}

type ForestMap struct {
	trees [][]bool
}

func input1() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	forestMap := ForestMap{}
	rowCnt := 0
	for scanner.Scan() {
		line := scanner.Text()
		forestRow := make([]bool, len(line))
		forestMap.trees = append(forestMap.trees, forestRow)
		for i, r := range line {
			switch r {
			case '.':
			case '#':
				forestMap.trees[rowCnt][i] = true
			default:
				panic("invalid rune in line")
			}
		}
		rowCnt += 1
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// Now that ForestMap is constructed, check all possible squares with tl corner at i,j
	squareCount := 0
	rows, cols := len(forestMap.trees), len(forestMap.trees[0])
	for i := range rows {
		for j := range cols {
			if !forestMap.trees[i][j] {
				continue
			}
			maxOffset := min(rows-i, cols-j)
			for offset := 1; offset < maxOffset; offset++ {
				if forestMap.trees[i+offset][j] &&
					forestMap.trees[i][j+offset] &&
					forestMap.trees[i+offset][j+offset] {
					squareCount += 1
				}
			}
		}
	}

	fmt.Printf("Total squares: %d\n", squareCount)
}

func input2() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	forestMap := ForestMap{}
	rowCnt := 0
	for scanner.Scan() {
		line := scanner.Text()
		forestRow := make([]bool, len(line))
		forestMap.trees = append(forestMap.trees, forestRow)
		for i, r := range line {
			switch r {
			case '.':
			case '#':
				forestMap.trees[rowCnt][i] = true
			default:
				panic("invalid rune in line")
			}
		}
		rowCnt += 1
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// Now that ForestMap is constructed, check all possible rotated squares with top or tl corner at i,j
	squareCount := 0
	rows, cols := len(forestMap.trees), len(forestMap.trees[0])
	for i := range rows {
		for j := range cols {
			if !forestMap.trees[i][j] {
				continue
			}
			// By construction, right and top points will be fine.
			for right := 1; right < min(rows-i, cols-j); right++ {
				for down := 0; down+right < rows-i; down++ {
					// Left most point.
					if j-down < 0 {
						continue
					}

					if forestMap.trees[i+down][j+right] &&
						forestMap.trees[i+down+right][j+right-down] &&
						forestMap.trees[i+right][j-down] {
						squareCount += 1
					}
				}
			}
		}
	}

	fmt.Printf("Total squares: %d\n", squareCount)
}
