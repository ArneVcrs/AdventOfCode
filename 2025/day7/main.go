package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	input, _ := os.Open("input.txt")
	defer input.Close()

	scanner := bufio.NewScanner(input)

	grid := [][]string{}
	cache := map[string]int{}

	for scanner.Scan() {
		grid = append(grid, strings.Split(scanner.Text(), ""))
	}

	middle := len(grid[0]) / 2

	result := explorePath(&grid, &cache, 1, middle)

	fmt.Println("Result", result)
}

func explorePath(grid *[][]string, cache *map[string]int, row, col int) int {
	key := fmt.Sprintf("%d,%d", row, col)
	if val, found := (*cache)[key]; found {
		return val
	}
	for (*grid)[row][col] != "^" {
		if row < len(*grid) - 1 {
			row++
		} else {
			return 1
		}
	}

	result := explorePath(grid, cache, row+1, col-1) + explorePath(grid, cache, row+1, col+1)
	(*cache)[key] = result
	return result

}