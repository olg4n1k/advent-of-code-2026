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

	new_cmds := rearrange(colors, cmds)
	fmt.Printf("New commands: %s\n", new_cmds)

	var pos uint
	var distance uint
	for _, cmd := range new_cmds {
		for {
			pos = step(pos)
			distance++
			if colors[pos] == cmd {
				break
			}
		}
	}

	fmt.Printf("Result: %d\n", distance)
}

func rearrange(colors [6]byte, cmds []byte) (new_cmds []byte) {
	counts := make(map[byte]uint)
	for _, cmd := range cmds {
		counts[cmd]++
	}

	new_cmds = make([]byte, 0)
	var c uint
	for {
		// iterate over colors
		color := colors[c]
		for {
			// consume current color
			if counts[color] == 0 {
				break
			}
			new_cmds = append(new_cmds, color)
			counts[color]--
		}

		next_c := c
		for {
			//find furthest color
			next_c = rStep(next_c)
			if counts[colors[next_c]] > 0 || next_c == c {
				break
			}
		}

		if next_c == c {
			// we've used all colors
			break
		}
		c = next_c
	}

	return
}

func step(x uint) uint {
	return (x + 1) % 6
}

func rStep(x uint) uint {
	return (x + 5) % 6
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
