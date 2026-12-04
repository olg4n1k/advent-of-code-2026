package main

import (
	// "cmp"
	"errors"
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

	barcodes, err := parseInput(data)
	check(err)

	var result int
	for _, barcode := range barcodes {
		result += getMinInstructions(barcode)
	}

	fmt.Printf("Result: %d\n", result)
}

func getMinInstructions(barcode string) (instructions int) {
	for instructions = 1; instructions < len(barcode); instructions++ {
		if checkCycle(barcode, instructions) {
			// fmt.Printf("Barcode %s needs %d instructions to print\n", barcode, instructions)
			return
		}
	}

	return len(barcode)
}

const wildcard = '?'

func checkCycle(barcode string, cycleLen int) bool {
	pattern := make([]rune, cycleLen)
	for i, r := range barcode {
		if i == cycleLen {
			break
		}
		pattern[i] = r
	}

	cycles := len(barcode) / cycleLen
	if len(barcode)%cycleLen == 0 {
		// no leftover cycle to check
		cycles--
	}

	// k - cycle number
	// i - offset within cycle
	for k := 1; k <= cycles; k++ {
		for i := 0; i < cycleLen && (k*cycleLen)+i < len(barcode); i++ {
			target := rune(barcode[(k*cycleLen)+i])
			if target != wildcard {
				if pattern[i] == wildcard {
					// now we know pattern's color in position i
					pattern[i] = target
				} else if pattern[i] != target {
					return false
				}
			}
		}
	}

	return true
}

func parseInput(data []uint8) (barcodes []string, err error) {
	barcodes = strings.Split(string(data), "\n")

	validChars := make(map[rune]struct{})
	for _, ch := range "roygbv?" {
		validChars[ch] = struct{}{}
	}

	for _, barcode := range barcodes {
		for _, ch := range barcode {
			if _, ok := validChars[ch]; !ok {
				return barcodes, errors.New("Encountered invalid input char")
			}
		}
	}
	return
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
