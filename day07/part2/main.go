package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type instruction struct {
	target    string
	neighbors []string
	values    [2]int
}

func main() {
	// data, err := os.ReadFile("test.txt")
	// target := "SHOVEL"
	data, err := os.ReadFile("input.txt")
	target := "X"
	check(err)

	instructions := parseInput(data)
	subset := getSubset(instructions, target)
	fmt.Printf("Got subset of %d instructions for %s (from %d total)\n", len(subset), target, len(instructions))

	matrix, values, key := buildMatrix(subset)
	// fancyPrint(matrix, values, key)

	known := simplifyMatrix(&matrix, &values, &key)
	if value, ok := known[target]; ok {
		fmt.Printf("Found %s = %v during simplification stage\n", target, value)
		panic("Unexpected success")
	}
	// fancyPrint(matrix, values, key)

	gauss(&matrix, &values, &key)
	fancyPrint(matrix, values, key)
}

func gauss(matrix *[][]int, values *[][2]int, key *map[string]int) {
	n := len(*matrix)
	m := len((*matrix)[0])

	// make triangle (kinda)
	for index := range n - 1 {
		// fmt.Printf("Subtracting row %d from the ones below\n", index)
		// find first column with non-zero element
		var k int
		for k = 0; k < m; k++ {
			if (*matrix)[index][k] != 0 {
				break
			}
			if k == m-1 {
				panic("Could not find non-zero value in the row")
			}
		}

		// zero it out in all rows below
		for i := index + 1; i < n; i++ {
			if (*matrix)[i][k] != 0 {
				// subtract index row * c from everything
				c := (*matrix)[i][k] * (*matrix)[index][k]
				for j := range m {
					(*matrix)[i][j] = (*matrix)[i][j] - c*(*matrix)[index][j]
				}
				(*values)[i][0] = (*values)[i][0] - c*(*values)[index][0]
				(*values)[i][1] = (*values)[i][1] - c*(*values)[index][1]
			}
		}
	}

	// profit?
}

func simplifyMatrix(matrix *[][]int, values *[][2]int, key *map[string]int) (known map[string][2]int) {
	known = make(map[string][2]int)

	for {
		// fancyPrint(*matrix, *values, *key)
		ok, index, k := findReducibleRow(*matrix)
		if !ok {
			return
		}

		// update affected rows
		knownValue := [2]int{(*values)[index][0] / (*matrix)[index][k], (*values)[index][1] / (*matrix)[index][k]}
		for i := range len(*matrix) {
			if i == index {
				continue
			}
			// zero out k position
			if (*matrix)[i][k] != 0 {
				(*values)[i][0] = (*values)[i][0] - (*matrix)[i][k]*knownValue[0]
				(*values)[i][1] = (*values)[i][1] - (*matrix)[i][k]*knownValue[1]
			}
			// drop k position
			(*matrix)[i] = slices.Delete((*matrix)[i], k, k+1)
		}
		// drop reduced row
		*matrix = slices.Delete(*matrix, index, index+1)

		// update values
		*values = slices.Delete(*values, index, index+1)

		// update key
		var knownVariable string
		for variable, j := range *key {
			if j == k {
				known[variable] = knownValue
				knownVariable = variable
			} else if j > k {
				(*key)[variable] = j - 1
			}
		}
		delete(*key, knownVariable)
	}
}

func findReducibleRow(matrix [][]int) (ok bool, index int, k int) {
	isReducible := func(row []int) (ok bool, index int) {
		var k int
		nonZeros := 0
		for j, c := range row {
			if c != 0 {
				if nonZeros > 0 {
					return false, -1
				}
				k = j
				nonZeros++
			}
		}
		return true, k
	}

	var row []int
	for index, row = range matrix {
		if ok, k = isReducible(row); ok {
			return
		}
	}
	return false, -1, -1
}

func fancyPrint(matrix [][]int, values [][2]int, key map[string]int) {
	if len(matrix) == 0 {
		fmt.Println("MATRIX 0x0")
		return
	}

	fmt.Printf("%dx%d matrix, %d values, %d variables\n", len(matrix), len(matrix[0]), len(values), len(key))
	// fmt.Println()
	// for i, row := range matrix {
	// 	fmt.Print("|")
	// 	for _, c := range row {
	// 		if c >= 0 {
	// 			fmt.Print(" ")
	// 		}
	// 		fmt.Printf("%d", c)
	// 	}
	// 	fmt.Printf(" | = (%d,%d)\n", values[i][0], values[i][1])
	// }

	// fmt.Printf("\nKey: %v\n", key)
}

func buildMatrix(instructions map[int]instruction) (matrix [][]int, values [][2]int, key map[string]int) {
	matrix = make([][]int, 0)
	key = make(map[string]int)

	for _, directions := range instructions {
		left, right := getEquation(directions.target, directions)
		addToMatrix(&matrix, &values, &key, left, right)
	}
	return
}

func getEquation(target string, directions instruction) (left map[string]int, right [2]int) {
	switch len(directions.neighbors) {
	case 0:
		left = map[string]int{target: 1}
		right = directions.values
		return
	case 1:
		left = map[string]int{target: 1, directions.neighbors[0]: -1}
		right = directions.values
		return
	case 2:
		left = map[string]int{target: -2, directions.neighbors[0]: 1, directions.neighbors[1]: 1}
		right = [2]int{0, 0}
		return
	}
	panic("Can't convert to equation")
}

func addToMatrix(matrix *[][]int, values *[][2]int, key *map[string]int, left map[string]int, right [2]int) {
	// register all new variables
	kLen := len(*key)
	newVariables := 0
	for variable := range left {
		if _, ok := (*key)[variable]; !ok {
			(*key)[variable] = kLen + newVariables
			newVariables++
		}
	}

	// pad existing rows for new variables
	if newVariables > 0 {
		for i, row := range *matrix {
			(*matrix)[i] = slices.Concat(row, make([]int, newVariables))
		}
	}

	// append new matrix row
	newRow := make([]int, len(*key))
	for variable, coefficient := range left {
		newRow[(*key)[variable]] = coefficient
	}
	*matrix = append(*matrix, newRow)

	// append right side
	*values = append(*values, right)
}

func getSubset(instructions map[int]instruction, target string) (subset map[int]instruction) {
	subset = make(map[int]instruction)

	queue := []string{target}
	seen := make(map[string]struct{})
	for {
		if len(queue) == 0 {
			break
		}
		current := queue[0]
		queue = queue[1:]
		if _, ok := seen[current]; ok {
			continue
		}
		seen[current] = struct{}{}

		for id, directions := range instructions {
			if _, ok := subset[id]; ok {
				// instruction already in subset
				continue
			}

			if isRelevant, otherVariables := checkRelevance(directions, current); isRelevant {
				subset[id] = directions
				for _, variable := range otherVariables {
					if _, ok := seen[variable]; !ok {
						queue = append(queue, variable)
					}
				}
			}
		}
	}
	return
}

func checkRelevance(directions instruction, relevantVariable string) (isRelevant bool, otherVariables []string) {
	if directions.target == relevantVariable {
		return true, directions.neighbors[:]
	}
	if len(directions.neighbors) > 0 && directions.neighbors[0] == relevantVariable {
		return true, append(directions.neighbors[:], directions.target)
	}
	if len(directions.neighbors) == 2 && directions.neighbors[1] == relevantVariable {
		return true, []string{directions.neighbors[0], directions.target}
	}
	return false, []string{}
}

func parseInput(data []byte) (instructions map[int]instruction) {
	instructions = make(map[int]instruction)
	re := regexp.MustCompile(`([A-Z]+) is (?:(?:at (\d+),(\d+))|(?:\+?(\-?\d+),\+?(\-?\d+) from ([A-Z]+))|(?:between ([A-Z]+) and ([A-Z]+)))`)

	for id, line := range strings.Split(string(data), "\n") {
		matches := re.FindStringSubmatch(line)
		target := matches[1]
		if matches[2] != "" {
			// 2, 3: coordinates
			instructions[id] = instruction{
				target:    target,
				neighbors: []string{},
				values:    [2]int{parseInt(matches[2]), parseInt(matches[3])},
			}
		} else if matches[4] != "" {
			// 4,5: distance 6: neighbor
			instructions[id] = instruction{
				target:    target,
				neighbors: []string{matches[6]},
				values:    [2]int{parseInt(matches[4]), parseInt(matches[5])},
			}
		} else if matches[7] != "" {
			// 7, 8: neighbors
			instructions[id] = instruction{
				target:    target,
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
