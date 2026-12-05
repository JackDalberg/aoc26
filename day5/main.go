package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	part1()
	part2()
}

type ButtonType uint8

const (
	ButtonInvalid ButtonType = iota
	ButtonAppend
	ButtonMultiply
	ButtonDivide
	ButtonReplace
	ButtonOctal
	ButtonBackspace
)

type Button struct {
	Type ButtonType
	A, B int
}

// CanStart says whether a button can be the start of a valid sequence.
func (b Button) CanStart() bool {
	return b.Type == ButtonAppend ||
		(b.Type == ButtonReplace && b.A == 0 && b.B != 0)
}

func parseButtons(r io.Reader) ([]Button, error) {
	buf := bufio.NewReader(r)
	buttons := make([]Button, 0, 10)
	for {
		// Read starting '[' or ' ' or EOF.
		b, err := buf.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return buttons, nil
			}
			return nil, err
		}
		if b == '\n' {
			break
		}
		if b == ' ' || b != '[' {
			continue
		}
		b, _ = buf.ReadByte()
		switch b {
		case '*':
			b, _ = buf.ReadByte()
			buttons = append(buttons, Button{Type: ButtonMultiply, A: int(b - '0')})

		case '/':
			b, _ = buf.ReadByte()
			buttons = append(buttons, Button{Type: ButtonDivide, A: int(b - '0')})

		case 'o':
			// Read 'ct'.
			_, _ = buf.ReadByte()
			_, _ = buf.ReadByte()
			buttons = append(buttons, Button{Type: ButtonOctal})

		case 'b':
			// Read 'ksp'.
			_, _ = buf.ReadByte()
			_, _ = buf.ReadByte()
			_, _ = buf.ReadByte()
			buttons = append(buttons, Button{Type: ButtonBackspace})

		// Either append or replace.
		// Number is already in byte b.
		default:
			bytes, _ := buf.Peek(1)
			if bytes[0] == ']' {
				buttons = append(buttons, Button{Type: ButtonAppend, A: int(b - '0')})
			} else {
				// Read '->'.
				_, _ = buf.ReadByte()
				_, _ = buf.ReadByte()
				to, _ := buf.ReadByte()
				buttons = append(buttons, Button{Type: ButtonReplace, A: int(b - '0'), B: int(to - '0')})
			}
		}
		// Read ']'.
		_, _ = buf.ReadByte()
	}
	return buttons, nil
}

func applyButton(val int, b Button) int {
	switch b.Type {
	case ButtonAppend:
		return val*10 + b.A

	case ButtonMultiply:
		return val * b.A

	case ButtonDivide:
		if b.A == 0 {
			panic("trying to divide by zero")
		}
		return val / b.A

	case ButtonReplace:
		strVal := strconv.Itoa(val)
		replaced := strings.ReplaceAll(strVal, strconv.Itoa(b.A), strconv.Itoa(b.B))
		nextVal, err := strconv.Atoi(replaced)
		if err != nil {
			panic(err)
		}
		return nextVal

	case ButtonOctal:
		base := 1
		newVal := 0
		// Treat val as octal and give it base10 representation.
		for val > 0 {
			newVal += (val % 8) * base
			base *= 10
			val /= 8
		}
		return newVal

	case ButtonBackspace:
		return val / 10

	default:
		return 0
	}
}

func reachableValues(buttons []Button, depth int) map[int]bool {
	reach := make(map[int]bool, len(buttons))
	reach[0] = true
	for range depth {
		newReach := make(map[int]bool, 2*len(reach))
		for _, but := range buttons {
			for val := range reach {
				newVal := applyButton(val, but)
				newReach[newVal] = true
			}
		}
		reach = newReach
	}
	return reach
}

// Maybe not good to just iterate until fixed point, but will work.
func allReachableValues(buttons []Button) map[int]bool {
	reach := make(map[int]bool, len(buttons))
	reach[0] = true
	for {
		newReach := make(map[int]bool, 2*len(reach))
		for _, but := range buttons {
			for val := range reach {
				newVal := applyButton(val, but)
				if newVal > 9999 {
					newReach[val] = true
				} else {
					newReach[newVal] = true
				}
			}
		}
		// Fixed point found.
		if len(reach) == len(newReach) {
			break
		}
		reach = newReach
	}
	return reach
}

func part1() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	buttons, err := parseButtons(f)
	if err != nil {
		panic(err)
	}

	reachable := reachableValues(buttons, 3)
	sum := 0
	for val := range reachable {
		sum += val
	}
	fmt.Printf("Sum of every number reachable in 3 button pushes: %d\n", sum)
}

func part2() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	buttons, err := parseButtons(f)
	if err != nil {
		panic(err)
	}

	reachable := allReachableValues(buttons)
	sum := 0
	for val := range reachable {
		sum += val
	}
	fmt.Printf("Sum of every number reachable in 3 button pushes: %d\n", sum)
}
