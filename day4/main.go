package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	input1()
	input2()
}

func input1() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	patternLens := make([]int, 0, 256)
Outer:
	for scanner.Scan() {
		barcode := scanner.Text()
		// Find smallest pattern by backtracking.
		// If char at pos i, then i = patternPos(i) + len(pattern).
		// Maybe search len(pattern) space?
		// Know upper bound at len(pattern) <= len(barcode).
		// Know lower bound at len(pattern) >= uniqueChars(barcode).
		// Know ? is any char.
		// Go through making map[char][]idx and then test constraints.
		runeIdxs := make(map[rune][]int)
		for idx, r := range barcode {
			if r == '?' {
				continue
			}
			runeIdxs[r] = append(runeIdxs[r], idx)
		}

		// Only ?s or 1 unique char needs 1 instruction.
		if len(runeIdxs) == 0 || len(runeIdxs) == 1 {
			patternLens = append(patternLens, 1)
			continue
		}

		// Check starting from lower bound until upper bound - 1.
		potential := make([]rune, len(barcode))
	Matching:
		for patternLen := len(runeIdxs); patternLen < len(barcode); patternLen++ {
			potential = append(potential[:0], make([]rune, patternLen)...)

			// Try to match this patternLen.
			for r, idxs := range runeIdxs {
				for _, idx := range idxs {
					i := idx % patternLen
					// Take empty slots.
					if potential[i] == 0 {
						potential[i] = r
						continue
					}
					// Slot already taken and not r, try next len.
					if potential[i] != r {
						continue Matching
					}
				}
			}

			// Found match.
			patternLens = append(patternLens, patternLen)
			// fmt.Printf("Barcode: %q\n\tPattern: %q\n", barcode, potential)
			continue Outer
		}

		// Couldn't find smaller than upper bound.
		patternLens = append(patternLens, len(barcode))
		// fmt.Printf("Barcode: %q\n\tPattern: %q\n", barcode, barcode)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	totalLen := 0
	for _, l := range patternLens {
		// fmt.Printf("Len: %d\n", l)
		totalLen += l
	}
	fmt.Printf("Total instructions used: %d\n", totalLen)
}

func input2() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	bytes, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}

	barcode := strings.ReplaceAll(string(bytes), "\n", "")
	// Find smallest pattern by backtracking.
	// If char at pos i, then i = patternPos(i) + len(pattern).
	// Maybe search len(pattern) space?
	// Know upper bound at len(pattern) <= len(barcode).
	// Know lower bound at len(pattern) >= uniqueChars(barcode).
	// Know ? is any char.
	// Go through making map[char][]idx and then test constraints.
	runeIdxs := make(map[rune][]int)
	for idx, r := range barcode {
		if r == '?' {
			continue
		}
		runeIdxs[r] = append(runeIdxs[r], idx)
	}

	// Check starting from lower bound until upper bound - 1.
	instructionsUsed := len(barcode)
	potential := make([]rune, len(barcode))
Outer:
	for patternLen := len(runeIdxs); patternLen < len(barcode); patternLen++ {
		potential = append(potential[:0], make([]rune, patternLen)...)

		// Try to match this patternLen.
		for r, idxs := range runeIdxs {
			slotsChanged := 0
			for _, idx := range idxs {
				// Early stop if 1 rune needs all spots, will starve others.
				if slotsChanged == patternLen {
					continue Outer
				}
				i := idx % patternLen

				// Take empty slots.
				if potential[i] == 0 {
					potential[i] = r
					slotsChanged += 1
					continue
				}
				// Slot already taken and not r, try next patternLen.
				if potential[i] != r {
					continue Outer
				}
			}
		}

		// Found match.
		instructionsUsed = patternLen
		break
	}
	fmt.Printf("Total instructions used: %d\n", instructionsUsed)
}
