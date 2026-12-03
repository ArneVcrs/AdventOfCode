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

func countTreeSquares(grid [][]byte, includeRotated bool) int {
	trees := getTrees(grid)

	squareCount := 0

	for i, a := range trees {
		for j, b := range trees {
			if i == j {
				continue
			}

			dy := b.y - a.y
			dx := b.x - a.x

			if !includeRotated && (dy != 0 && dx != 0)  {
				continue
			} 

			c := Point{y: b.y + dx, x: b.x - dy}
			d := Point{y: a.y + dx, x: a.x - dy}

			if isTree(grid, c) && isTree(grid, d) {
				squareCount++
			}
		}
	}

	return squareCount / 4
}

func getTrees(grid [][]byte) []Point {
	var trees []Point
	for y, row := range grid {
		for x, cell := range row {
			if cell == '#' {
				trees = append(trees, Point{y, x})
			}
		}
	}

	return trees
}

func isInBounds(grid [][]byte, p Point) bool {
	return p.y >= 0 && p.y < len(grid) && p.x >= 0 && p.x < len(grid[p.y])
}

func isTree(grid [][]byte, p Point) bool {
	return isInBounds(grid, p) && grid[p.y][p.x] == '#'
}

func part1(grid [][]byte) int {
	return countTreeSquares(grid, false)
}

func part2(grid [][]byte) int {
	return countTreeSquares(grid, true)
}

func main() {
	grid := parse("input.txt")

	fmt.Println("part1 result:", part1(grid))
	fmt.Println("part2 result:", part2(grid))
}
