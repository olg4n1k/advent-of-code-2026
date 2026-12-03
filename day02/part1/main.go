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
	// "strings"
)

func main() {
	// cmds, err := os.ReadFile("test.txt")
	cmds, err := os.ReadFile("input.txt")
	check(err)

	colors := [...]byte{'r', 'o', 'y', 'g', 'b', 'v'}

	var pos uint
	var distance uint
	for _, cmd := range cmds {
		for {
			pos = step(pos)
			distance++
			if colors[pos] == cmd {
				break
			}
		}
	}

	fmt.Printf("Result: %d", distance)
}

func step(x uint) uint {
	return (x + 1) % 6
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
