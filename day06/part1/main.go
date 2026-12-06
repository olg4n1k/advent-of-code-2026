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

func main() {
	// data, err := os.ReadFile("test.txt")
	data, err := os.ReadFile("input.txt")
	check(err)

	manual := parseInput(data)
	graph := saturate(manual)
	result := findCenter(graph)

	fmt.Printf("Result: %d\n", result)
}

func findCenter(graph map[int]map[int]struct{}) int {
	n := int(math.Sqrt(float64(len(graph))))
	corners, edges := findCornersAndEdges(graph)

	any := func(x int) bool { return true }

	path := []int{}
	appendPath := func(set map[int]struct{}, condition predicate) int {
		x := nextWithCondition(set, condition)
		path = append(path, x)
		return x
	}

	// 1) pick a random corner
	current := appendPath(corners, any)
	// 2) choose an edge to follow
	current = appendPath(graph[current], any)

	// 3) follow it until the middle
	for {
		if len(path) == n/2+1 {
			break
		}
		nextEdge := func(x int) bool {
			if _, ok := edges[x]; ok {
				return x != path[len(path)-2]
			}
			return false
		}
		current = appendPath(graph[current], nextEdge)
	}

	// 4) go perpendicular until the center
	neighbor := path[len(path)-2]
	parallel := []int{neighbor}
	for {
		if len(parallel) == n/2+1 {
			break
		}

		current, neighbor = nextWithNeighbor(graph, path, parallel)
		path = append(path, current)
		parallel = append(parallel, neighbor)
	}

	return current
}

func nextWithNeighbor(graph map[int]map[int]struct{}, path []int, parallel []int) (candidate int, neighborCandidate int) {
	current := path[len(path)-1]
	neighbor := parallel[len(parallel)-1]

	for candidate = range graph[current] {
		if candidate == path[len(path)-2] || candidate == neighbor {
			continue
		}

		for neighborCandidate = range graph[neighbor] {
			if len(parallel) > 1 && neighborCandidate == parallel[len(parallel)-2] || neighborCandidate == current {
				continue
			}
			if _, ok := graph[candidate][neighborCandidate]; ok {
				return
			}
		}
	}
	panic("Can't find candidate/neighbor pair")
}

func nextWithCondition(set map[int]struct{}, condition predicate) int {
	for candidate := range set {
		if condition(candidate) {
			return candidate
		}
	}
	panic("Can't find candidate that satisfies condition")
}

func findCornersAndEdges(graph map[int]map[int]struct{}) (corners map[int]struct{}, edges map[int]struct{}) {
	corners = make(map[int]struct{})
	edges = make(map[int]struct{})

	for x, edgeMap := range graph {
		switch len(edgeMap) {
		case 2:
			corners[x] = struct{}{}
		case 3:
			edges[x] = struct{}{}
		}
	}
	return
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

func check(e error) {
	if e != nil {
		panic(e)
	}
}
