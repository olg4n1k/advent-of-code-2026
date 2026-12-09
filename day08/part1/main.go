package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
)

func main() {
	// data, err := os.ReadFile("test.txt")
	data, err := os.ReadFile("input.txt")
	check(err)

	seed, start, length := parseInput(data)
	password := calcPassword(seed, start, length)

	fmt.Printf("Result: %v\n", password)
}

func calcPassword(seed string, start, length int) (password string) {
	buffer := []rune(seed)

	n := 1
	for {
		if len(buffer) >= start+length-1 {
			break
		}

		tail := slices.Clone(buffer[n-1 : 2*n-1])
		slices.Reverse(tail)
		buffer = slices.Concat(buffer, tail)
		n++
	}

	return string(buffer[start-1 : start+length-1])
}

func parseInput(data []byte) (seed string, start, length int) {
	re := regexp.MustCompile(`Seed: ([a-z]+)
Password start: (\d+)
Password length: (\d+)`)

	matches := re.FindStringSubmatch(string(data))
	seed = matches[1]
	start = parseInt(matches[2])
	length = parseInt(matches[3])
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
