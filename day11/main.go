package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	part1()
	part2()
}

type Rule struct {
	NegateAcc    bool
	HasPredicate bool
	GreaterThan  bool
	Value        int
	Predicate    int
}

type Span struct {
	l, r int
}

func (r Rule) apply(acc int) int {
	if r.HasPredicate {
		if r.GreaterThan && acc <= r.Predicate {
			return acc
		}
		if !r.GreaterThan && acc >= r.Predicate {
			return acc
		}
	}
	if r.NegateAcc {
		return r.Value - acc
	}
	return r.Value + acc
}

// InvApply space blowup is real. Instead, just keep track of Span.
func (r Rule) invApply(spans, buf []Span) []Span {
	for _, span := range spans {
		preL, preR := span.l-r.Value, span.r-r.Value
		if r.NegateAcc {
			preL, preR = r.Value-span.r, r.Value-span.l
		}
		preSpan := Span{l: preL, r: preR}
		if !r.HasPredicate {
			buf = append(buf, preSpan)
			continue
		}
		// Now chop span and preSpan into predicate.
		if r.GreaterThan {
			if span.l <= r.Predicate {
				span.r = min(span.r, r.Predicate)
				buf = append(buf, span)
			}
			if preSpan.r > r.Predicate {
				preSpan.l = max(preSpan.l, r.Predicate+1)
				buf = append(buf, preSpan)
			}
		} else {
			if span.r >= r.Predicate {
				span.l = max(span.l, r.Predicate)
				buf = append(buf, span)
			}
			if preSpan.l < r.Predicate {
				preSpan.r = min(preSpan.r, r.Predicate-1)
				buf = append(buf, preSpan)
			}
		}
	}
	return buf
}

func parseRule(line string) Rule {
	r := Rule{}
	fields := strings.Fields(line)
	// Drop "acc", "="
	fields = fields[2:]
	switch fields[0] {
	case "acc":
		negative := fields[1] == "-"
		num, err := strconv.Atoi(fields[2])
		if err != nil {
			panic(err)
		}
		if negative {
			num = -num
		}
		r.Value = num

	default:
		num, err := strconv.Atoi(fields[0])
		if err != nil {
			panic(err)
		}
		r.Value = num
		r.NegateAcc = fields[1] == "-"
	}

	// Drop "acc", "+"/"-", num | num, "+"/"-", "acc"
	fields = fields[3:]
	if len(fields) != 0 {
		r.HasPredicate = true
		// Drop "if", "acc"
		fields = fields[2:]
		r.GreaterThan = fields[0] == ">"
		num, err := strconv.Atoi(fields[1])
		if err != nil {
			panic(err)
		}
		r.Predicate = num
	}
	return r
}

func mergeSpans(spans []Span) []Span {
	if len(spans) <= 1 {
		return spans
	}
	slices.SortFunc(spans, func(a, b Span) int { return cmp.Compare(a.l, b.l) })
	idx := 0
	// Merge overlapping spans and shorten to valid spans.
	for _, span := range spans[1:] {
		if spans[idx].r >= span.l-1 {
			spans[idx].r = max(spans[idx].r, span.r)
		} else {
			idx += 1
			spans[idx] = span
		}
	}
	return spans[:idx+1]
}

// invSpanStep takes outSpans to reuse memory. Works if nil.
func invStep(spans []Span, r Rule, outSpans []Span) []Span {
	outSpans = r.invApply(spans, outSpans)
	return mergeSpans(outSpans)
}

func part1() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	rules := make([]Rule, 0, 128)
	for scanner.Scan() {
		line := scanner.Text()
		rule := parseRule(line)
		rules = append(rules, rule)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	acc := 2026
	for _, rule := range rules {
		acc = rule.apply(acc)
	}
	fmt.Printf("The location ID for item number 2026 is %d\n", acc)
}

func part2() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	rules := make([]Rule, 0, 128)
	for scanner.Scan() {
		line := scanner.Text()
		rule := parseRule(line)
		rules = append(rules, rule)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	validSpans := make([]Span, 0, 4096)
	buf := make([]Span, 0, 4096)
	validSpans = append(validSpans, Span{l: 2026, r: 2026})
	for _, rule := range slices.Backward(rules) {
		buf = invStep(validSpans, rule, buf)
		// Swap to reuse memory.
		validSpans, buf = buf, validSpans[:0]
	}

	count := 0
	for _, span := range validSpans {
		count += span.r - span.l + 1
	}

	fmt.Printf("The number location IDs for item number 2026 is %d\n", count)
}
