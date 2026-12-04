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
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1; j++ {
			for a := 0; i+a < n; a++ {
				for b := 1; j+b < n; b++ {
					// (i, j) - leftmost highest point
					// (i + a, j + b) - highest rightmost point
					if j-a >= 0 && i+a+b < n {
						// (i + b, j - a) and (i + a + b, j + b - a) are in bounds
						if forest[i][j] && forest[i+a][j+b] && forest[i+b][j-a] && forest[i+a+b][j+b-a] {
							squares++
						}
					}
				}
			}
		}
	}

	fmt.Printf("Result: %d\n", squares)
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
