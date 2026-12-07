package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type instruction struct {
	neighbors []string
	values    [2]int
}

func main() {
	// data, err := os.ReadFile("test.txt")
	data, err := os.ReadFile("input.txt")
	check(err)

	instructions := parseInput(data)
	result := find(instructions, "SHOVEL")

	fmt.Printf("Result: %v\n", result)
}

func find(instructions map[string]instruction, target string) [2]int {
	located := make(map[string][2]int)
	resolveDfs(instructions, &located, target)
	return located[target]
}

func resolveDfs(instructions map[string]instruction, located *map[string][2]int, target string) {
	if _, ok := (*located)[target]; ok {
		return
	}

	directions := instructions[target]
	switch len(directions.neighbors) {
	case 0:
		(*located)[target] = directions.values
		return
	case 1:
		source := directions.neighbors[0]
		if _, ok := (*located)[source]; !ok {
			resolveDfs(instructions, located, source)
		}
		(*located)[target] = [2]int{directions.values[0] + (*located)[source][0], directions.values[1] + (*located)[source][1]}
		return
	case 2:
		a := directions.neighbors[0]
		b := directions.neighbors[1]
		if _, ok := (*located)[a]; !ok {
			resolveDfs(instructions, located, a)
		}
		if _, ok := (*located)[b]; !ok {
			resolveDfs(instructions, located, b)
		}
		(*located)[target] = [2]int{((*located)[a][0] + (*located)[b][0]) / 2, ((*located)[a][1] + (*located)[b][1]) / 2}
		return
	}
	panic("Unknown instruction")
}

func parseInput(data []byte) (instructions map[string]instruction) {
	instructions = make(map[string]instruction)
	re := regexp.MustCompile(`([A-Z]+) is (?:(?:at (\d+),(\d+))|(?:\+?(\-?\d+),\+?(\-?\d+) from ([A-Z]+))|(?:between ([A-Z]+) and ([A-Z]+)))`)

	for _, line := range strings.Split(string(data), "\n") {
		matches := re.FindStringSubmatch(line)
		target := matches[1]
		if matches[2] != "" {
			// 2, 3: coordinates
			instructions[target] = instruction{
				neighbors: []string{},
				values:    [2]int{parseInt(matches[2]), parseInt(matches[3])},
			}
		} else if matches[4] != "" {
			// 4,5: distance 6: neighbor
			instructions[target] = instruction{
				neighbors: []string{matches[6]},
				values:    [2]int{parseInt(matches[4]), parseInt(matches[5])},
			}
		} else if matches[7] != "" {
			// 7, 8: neighbors
			instructions[target] = instruction{
				neighbors: []string{matches[7], matches[8]},
			}
		} else {
			panic("Unable to parse instructions")
		}
	}
	return
}

func parseInt(s string) int {
	i64, e := strconv.ParseInt(s, 0, 32)
	check(e)
	return int(i64)
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
