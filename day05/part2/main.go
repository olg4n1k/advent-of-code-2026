package main

import (
	// "cmp"
	"fmt"
	// "slices"
	// "maps"
	"os"
	// "reflect"
	"regexp"
	// "math"
	// "slices"
	"strconv"
	"strings"
)

type button struct {
	op      string
	numbers []int64
}

func main() {
	// data, err := os.ReadFile("test.txt")
	data, err := os.ReadFile("input.txt")
	check(err)

	buttons := parseInput(data)
	valueSet := bfs(buttons, 0)

	var result int64
	for value := range valueSet {
		result += value
	}

	fmt.Printf("Result: %d\n", result)
}

func bfs(buttons []button, seed int64) (valueSet map[int64]struct{}) {
	valueSet = make(map[int64]struct{})

	queue := []int64{seed}
	for {
		if len(queue) == 0 {
			return
		}
		value := queue[0]
		queue = queue[1:]

		for _, b := range buttons {
			result := press(b, value)
			if result == value || result > 9999 {
				// this button does nothing
				continue
			}
			if _, ok := valueSet[result]; !ok {
				valueSet[result] = struct{}{}
				queue = append(queue, result)
			}
		}
	}
}

func press(b button, n int64) int64 {
	switch b.op {
	case "apnd":
		return n*10 + b.numbers[0]
	case "*":
		return n * b.numbers[0]
	case "/":
		return n / b.numbers[0]
	case "->":
		// nStr := strconv.FormatInt(n, 0)
		// aStr := strconv.FormatInt(b.numbers[0], 0)
		// bStr := strconv.FormatInt(b.numbers[1], 0)
		updated := strings.ReplaceAll(strconv.FormatInt(n, 10), strconv.FormatInt(b.numbers[0], 10), strconv.FormatInt(b.numbers[1], 10))
		rN, e := strconv.ParseInt(updated, 0, 32)
		check(e)
		return rN
	case "oct":
		octN, e := strconv.ParseInt(strconv.FormatInt(n, 8), 0, 32)
		check(e)
		return octN
	case "bksp":
		return n / 10
	}
	panic("Unknown button")
}

func parseInput(data []byte) (buttons []button) {
	buttons = make([]button, 0)

	buttonRe := regexp.MustCompile(`\[([^\]]+)\]`)
	numRe := regexp.MustCompile(`(\*|/)?(\d)(?:\->(\d))?`)

	for _, buttonMatches := range buttonRe.FindAllStringSubmatch(string(data), -1) {
		definition := buttonMatches[1]

		var current button
		if definition == "oct" || definition == "bksp" {
			current = button{op: definition, numbers: []int64{}}
		} else {
			// 1: op? 2: n1 3: n2?
			matches := numRe.FindStringSubmatch(definition)
			n1, e := strconv.ParseInt(matches[2], 0, 32)
			check(e)

			if len(matches[1]) > 0 {
				// *A or /A
				current = button{op: matches[1], numbers: []int64{n1}}
			} else if len(matches[3]) > 0 {
				// A->B
				n2, e := strconv.ParseInt(matches[3], 0, 32)
				check(e)
				current = button{op: "->", numbers: []int64{n1, n2}}
			} else {
				// A
				current = button{op: "apnd", numbers: []int64{n1}}
			}
		}
		buttons = append(buttons, current)
	}

	return
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
