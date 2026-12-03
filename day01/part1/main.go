package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	// "reflect"
	// "math"
	"slices"
	"strconv"
	"strings"
)

func main() {
	// data, err := os.ReadFile("test.txt")
	data, err := os.ReadFile("input.txt")
	check(err)

	ids := parseInput(data)

	counts := countIds(ids)
	result := slices.SortedFunc(maps.Keys(counts), func(i, j int) int { return -cmp.Compare(counts[i], counts[j]) })

	fmt.Printf("Result: %d", result[0]*result[1]*result[2])
}

func countIds(ids []int) (counts map[int]int) {
	counts = make(map[int]int)
	for _, i := range ids {
		counts[i]++
	}
	return
}

func parseInput(data []uint8) (ids []int) {
	lines := strings.Split(string(data), "\n")
	ids = make([]int, len(lines))

	for i, line := range lines {
		n, e := strconv.ParseInt(line, 0, 32)
		check(e)
		ids[i] = int(n)
	}
	return
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
