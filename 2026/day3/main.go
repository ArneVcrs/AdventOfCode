package main

import (
	"bufio"
	"fmt"
	"os"
)

func parse(filename string) [][]byte {
	input, _ := os.Open(filename)
	defer input.Close()

	var grid [][]byte

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := []byte(scanner.Text())
		grid = append(grid, line)
	}

	if scanner.Err() != nil {
		fmt.Fprintln(os.Stderr, "error:", scanner.Err())
		os.Exit(1)
	}

	return grid
}

func part1(grid [][]byte) int {
	squareCount := 0
	for y, row := range grid {
		for x, col := range row {
			if col == '#' {
				squareCount += countTreeSquares(grid, y, x)
			}
		}
	}

	return squareCount
}

func countTreeSquares(grid [][]byte, y, x int) int {
	gridSize := len(grid)
	squareCount := 0

	for i := 1; i < gridSize; i++ {
		if y + i >= gridSize || x + i >= gridSize {
			break
		}

		if grid[y][x + i] == '#' && grid[y + i][x + i] == '#' && grid[y + i][x] == '#' {
			squareCount++
		}
	}

	return squareCount
}

func part2() int {
	return 0
}

func main() {
	grid := parse("input.txt")

	fmt.Println("part1 result:", part1(grid))
	fmt.Println("part2 result:", part2())
}