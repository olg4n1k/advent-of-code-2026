package main

import (
	// "cmp"
	"fmt"
	// "iter"
	// "maps"
	"os"
	// "slices"
	// "reflect"
	"math"
	"regexp"
	// "slices"
	"strconv"
	"strings"
)

type predicate func(x int) bool
type transform func(i int, j int) (x int, y int)

func main() {
	// data, coordinates, target := getInput(true)
	data, coordinates, target := getInput(false)

	manual := parseInput(data)
	graph := saturate(manual)
	grid := buildGrid(graph)

	x, y := getCoordinates(grid, coordinates, target)

	fmt.Printf("Result: %d,%d\n", x, y)
}

func getCoordinates(grid [][]int, coordinates map[int][2]int, target int) (int, int) {
	i1, j1 := findOnGrid(grid, 1)
	i2, j2 := findOnGrid(grid, 2)
	i3, j3 := findOnGrid(grid, 3)

	fmt.Printf("%d, %d -> %v\n", i1, j1, coordinates[1])
	fmt.Printf("%d, %d -> %v\n", i2, j2, coordinates[2])
	fmt.Printf("%d, %d -> %v\n", i3, j3, coordinates[3])

	x1, y1 := coordinates[1][0], coordinates[1][1]
	x2, y2 := coordinates[2][0], coordinates[2][1]
	x3, y3 := coordinates[3][0], coordinates[3][1]

	var f transform
	if intAbs(i1, i2) == intAbs(x1, x2) && intAbs(i1, i3) == intAbs(x1, x3) && intAbs(i2, i3) == intAbs(x2, x3) {
		// i ~> x, j ~> y
		fX := getAxisTransform(i1, i2, i3, x1, x2, x3)
		fY := getAxisTransform(j1, j2, j3, y1, y2, y3)
		f = func(i, j int) (x int, y int) { return fX(i), fY(j) }
	} else {
		// i ~> y, j ~> x
		fX := getAxisTransform(j1, j2, j3, x1, x2, x3)
		fY := getAxisTransform(i1, i2, i3, y1, y2, y3)
		f = func(i, j int) (x int, y int) { return fX(j), fY(i) }
	}

	i, j := findOnGrid(grid, target)
	return f(i, j)
}

func getAxisTransform(i1, i2, i3, x1, x2, x3 int) func(i int) int {
	if (i1 > i2) == (x1 > x2) && (i1 > i3) == (x1 > x3) {
		return func(i int) int { return i - i1 + x1 }
	} else {
		return func(i int) int { return i1 - i + x1 }
	}
}

func findOnGrid(grid [][]int, x int) (i int, j int) {
	for i = range len(grid) {
		for j = range len(grid) {
			if grid[i][j] == x {
				return
			}
		}
	}
	panic("Can't find light on the grid")
}

func buildGrid(graph map[int]map[int]struct{}) (grid [][]int) {
	n := int(math.Sqrt(float64(len(graph))))
	grid = make([][]int, n)
	for i := range n {
		grid[i] = make([]int, n)
	}

	// pick a random corner
	grid[0][0] = findCorner(graph)

	// choose an edge to follow
	grid[0][1] = getWithCondition(graph[grid[0][0]], func(x int) bool { return true })
	// follow it horizontally
	for j := 2; j < n; j++ {
		nextEdge := func(x int) bool {
			return x != grid[0][j-2] && len(graph[x]) < 4
		}
		grid[0][j] = getWithCondition(graph[grid[0][j-1]], nextEdge)
	}

	// pick the other edge from the start
	grid[1][0] = getWithCondition(graph[grid[0][0]], func(x int) bool { return x != grid[0][1] })
	// follow it vertically
	for i := 2; i < n; i++ {
		nextEdge := func(x int) bool {
			return x != grid[i-2][0] && len(graph[x]) < 4
		}
		grid[i][0] = getWithCondition(graph[grid[i-1][0]], nextEdge)
	}

	// fill the rest of the grid
	for i := 1; i < n; i++ {
		for j := 1; j < n; j++ {
			alignedAbove := func(x int) bool {
				if x == grid[i-1][j-1] || (j > 2 && x == grid[i][j-2]) {
					return false
				}
				_, ok := graph[grid[i-1][j]][x]
				return ok
			}
			grid[i][j] = getWithCondition(graph[grid[i][j-1]], alignedAbove)
		}
	}

	return
}

func getWithCondition(set map[int]struct{}, condition predicate) int {
	for candidate := range set {
		if condition(candidate) {
			return candidate
		}
	}
	panic("Can't find candidate that satisfies condition")
}

func findCorner(graph map[int]map[int]struct{}) int {
	for x, edgeMap := range graph {
		if len(edgeMap) == 2 {
			return x
		}
	}
	panic("No corners!")
}

func saturate(manual map[int][]int) (graph map[int]map[int]struct{}) {
	graph = make(map[int]map[int]struct{})

	for light, connections := range manual {
		for _, connection := range connections {
			safeInsert(graph, light, connection)
		}
	}
	return
}

func safeInsert(graph map[int]map[int]struct{}, x int, y int) {
	if _, ok := graph[x]; !ok {
		graph[x] = make(map[int]struct{})
	}
	if _, ok := graph[y]; !ok {
		graph[y] = make(map[int]struct{})
	}
	graph[x][y] = struct{}{}
	graph[y][x] = struct{}{}
}

func parseInput(data []byte) (manual map[int][]int) {
	manual = make(map[int][]int)
	re := regexp.MustCompile(`(\d+)\-([\d,]+)`)

	for _, line := range strings.Split(string(data), "\n") {
		matches := re.FindStringSubmatch(line)
		light := parseInt(matches[1])
		connections := make([]int, 0)
		for _, chunk := range strings.Split(matches[2], ",") {
			connections = append(connections, parseInt(chunk))
		}
		manual[light] = connections
	}
	return
}

func parseInt(s string) int {
	i64, e := strconv.ParseInt(s, 0, 32)
	check(e)
	return int(i64)
}

func getInput(isTest bool) (data []byte, coordinates map[int][2]int, target int) {
	var err error
	if isTest {
		coordinates = map[int][2]int{
			1: {11, 20},
			2: {10, 22},
			3: {12, 20},
		}
		target = 7
		data, err = os.ReadFile("test.txt")
	} else {
		coordinates = map[int][2]int{
			1: {47, 30},
			2: {29, 59},
			3: {56, 35},
		}
		target = 2026
		data, err = os.ReadFile("input.txt")
	}
	check(err)
	return
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func intAbs(x, y int) int {
	if x > y {
		return x - y
	}
	return y - x
}
