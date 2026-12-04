package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func main() {
	input1()
	input2()
}

type FreqCounter struct {
	buf    []int
	counts []int
}

func (f *FreqCounter) Insert(val int) {
	idx := slices.Index(f.buf, val)
	// val not in slice.
	if idx < 0 {
		f.buf = append(f.buf, val)
		f.counts = append(f.counts, 1)
		return
	}

	f.counts[idx] += 1
	for idx > 0 && f.counts[idx] > f.counts[idx-1] {
		f.swap(idx, idx-1)
		idx -= 1
	}
}

func (f *FreqCounter) swap(i, j int) {
	f.buf[i], f.buf[j] = f.buf[j], f.buf[i]
	f.counts[i], f.counts[j] = f.counts[j], f.counts[i]
}

func (f *FreqCounter) GetTop(n int) []int {
	return slices.Clone(f.buf[:n])
}

func (f *FreqCounter) GetBottom(n int) []int {
	return slices.Clone(f.buf[len(f.buf)-n:])
}

// Find 3 most common IDs and return their product.
func input1() {
	f, err := os.Open("input1.txt")
	if err != nil {
		panic("unable to read input1.txt")
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	freqCounter := FreqCounter{}
	for s.Scan() {
		line := s.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(fmt.Sprintf("unable to convert %q to number", line))
		}
		freqCounter.Insert(num)
	}

	err = s.Err()
	if err != nil {
		panic("scanner error: " + err.Error())
	}

	triple := freqCounter.GetTop(3)
	fmt.Printf("Product of 3 most common IDs: %d\n", triple[0]*triple[1]*triple[2])
}

// Find 3 least common IDS and return their product.
func input2() {
	f, err := os.Open("input1.txt")
	if err != nil {
		panic("unable to read input1.txt")
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	freqCounter := FreqCounter{}
	for s.Scan() {
		line := s.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(fmt.Sprintf("unable to convert %q to number", line))
		}
		freqCounter.Insert(num)
	}

	err = s.Err()
	if err != nil {
		panic("scanner error: " + err.Error())
	}

	triple := freqCounter.GetBottom(3)
	fmt.Printf("Product of 3 least common IDs: %d\n", triple[0]*triple[1]*triple[2])
}
