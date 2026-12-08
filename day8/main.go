package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

func main() {
	part1()
	part2()
}

func part1() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	bytes, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}
	lines := strings.Split(string(bytes), "\n")
	seed := strings.Split(lines[0], " ")[1]
	start, err := strconv.Atoi(strings.Split(lines[1], " ")[2])
	if err != nil {
		panic(err)
	}
	length, err := strconv.Atoi(strings.Split(lines[2], " ")[2])
	if err != nil {
		panic(err)
	}

	fmt.Printf("Seed: %q\nStart: %d\nLength: %d\n", seed, start, length)
	phrase := seed
	step := 1
	for len(phrase) < start+length {
		rev := []rune(phrase[step-1 : (2*step)-1])
		slices.Reverse(rev)
		phrase += string(rev)
		step += 1
	}
	fmt.Printf("The password is %q\n\n", phrase[start-1:start-1+length])
}

func part2() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}
	lines := strings.Split(string(b), "\n")
	seed := strings.Split(lines[0], " ")[1]
	start, err := strconv.Atoi(strings.Split(lines[1], " ")[2])
	if err != nil {
		panic(err)
	}
	length, err := strconv.Atoi(strings.Split(lines[2], " ")[2])
	if err != nil {
		panic(err)
	}
	const offset = 100_000_000_000_000
	fmt.Printf("Seed: %q\nStart: %d\nLength: %d\nOffset: %d\n", seed, start, length, offset)

	// Only need 14_142_137 steps.
	const exactLength = 14_142_136
	// So we only need to keep the first 2* that steps values and find what gets put onto the offset for password.
	bytes := make([]byte, 0, 2*exactLength)
	bytes = append(bytes, []byte(seed)...)
	totalLen := len(seed)
	var once sync.Once
	for step := 1; step <= exactLength; step++ {
		if len(bytes) != 2*exactLength {
			rev := slices.Clone(bytes[step-1 : (2*step)-1])
			slices.Reverse(rev)
			end := min(max(0, 2*exactLength-len(bytes)), len(rev))
			rev = rev[0:end]
			bytes = append(bytes, rev...)
		} else {
			once.Do(func() { fmt.Println("bytes at full length") })
		}
		totalLen += step
	}

	// This will be the final step, calc the offsets for the password.
	password := make([]byte, 0, length)
	idx := totalLen - (offset + start)
	fmt.Printf("Total len: %d\nIdx: %d\n", totalLen, idx)
	// Copy bytes before the are reversed.
	password = append(password, bytes[exactLength+idx-length:exactLength+idx]...)
	slices.Reverse(password)
	fmt.Printf("The password is %q\n\n", password)
}
