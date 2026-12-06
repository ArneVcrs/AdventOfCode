package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func parse(filename string) []string {
	input, _ := os.Open(filename)
	defer input.Close()
	scanner := bufio.NewScanner(input)

	var barcodes []string

	for scanner.Scan() {
		barcodes = append(barcodes, scanner.Text())
	}

	if scanner.Err() != nil {
		fmt.Fprintln(os.Stderr, "error:", scanner.Err())
		os.Exit(1)
	}

	return barcodes
}

func isValidLength(barcode string, length int) bool {
	for lane := 0; lane <= length - 1; lane++ {
		seenChar := byte(0)
		for i := lane; i < len(barcode); i += length {
			char := barcode[i]
			if char == '?' {
				continue
			} else if seenChar == 0 {
				seenChar = char
			} else if char != seenChar {
				return false
			}
		}
	}
	return true
}

func part1(barcodes []string) int {
	instructionCount := 0

	for _, barcode := range barcodes {
		for i := 1; i <= len(barcode); i++ {
			if isValidLength(barcode, i)  {
				instructionCount += i
				break
			}
		}
	}

	return instructionCount
}

func part2(barcodes []string) int {
	barcode := strings.Join(barcodes, "")
	
	return part1([]string {barcode})
}

func main() {
	barcodes := parse("input.txt")

	fmt.Println("part1 result:", part1(barcodes))
	fmt.Println("part1 result:", part2(barcodes))
}