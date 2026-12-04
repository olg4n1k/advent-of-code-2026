package main

import (
	// "cmp"
	"fmt"
	// "maps"
	"os"
	// "reflect"
	// "math"
	// "slices"
	// "strconv"
	"strings"
)

func main() {
	// data, err := os.ReadFile("test.txt")
	data, err := os.ReadFile("input.txt")
	check(err)

	forest := parseInput(data)
	n := len(forest)

	var squares uint
	for k := 1; k < n; k++ {
		// iter over square size
		for i := 0; i+k < n; i++ {
			for j := 0; j+k < n; j++ {
				if forest[i][j] && forest[i+k][j] && forest[i][j+k] && forest[i+k][j+k] {
					squares++
				}
			}
		}
	}

	fmt.Printf("Result: %d", squares)
}

func parseInput(data []uint8) (forest [][]bool) {
	lines := strings.Split(string(data), "\n")
	forest = make([][]bool, len(lines))

	for i, line := range lines {
		forest[i] = make([]bool, len(line))
		for j, ch := range line {
			forest[i][j] = ch == '#'
		}
	}
	return
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
