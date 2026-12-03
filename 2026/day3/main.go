package main

import (
	"bufio"
	"fmt"
	"os"
)

type Point struct {
	y, x int
}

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

func inBounds(grid [][]byte, p Point) bool {
	return p.y >= 0 && p.y < len(grid) && p.x >= 0 && p.x < len(grid[p.y])
}

func isTree(grid [][]byte, p Point) bool {
	return inBounds(grid, p) && grid[p.y][p.x] == '#'
}

func part2(grid [][]byte) int {
	var trees []Point
	for y, row := range grid {
		for x, cell := range row {
			if cell == '#' {
				trees = append(trees, Point{y, x})
			}
		}
	}

	squareCount := 0
	for i, a := range trees {
		for j, b := range trees {
			if i == j {
				continue
			}

			dy := b.y - a.y
			dx := b.x - a.x

			c := Point{y: b.y + dx, x: b.x - dy}
			d := Point{y: a.y + dx, x: a.x - dy}

			if isTree(grid, c) && isTree(grid, d) {
				squareCount++
			}
		}
	}

	return squareCount / 4
}

func main() {
	grid := parse("input.txt")

	fmt.Println("part1 result:", part1(grid))
	fmt.Println("part2 result:", part2(grid))
}