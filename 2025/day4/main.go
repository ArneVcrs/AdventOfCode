package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
)

func main() {
	input, _ := os.Open("input.txt")
	defer input.Close()

	result := 0

	grid := [][]string{}

	scanner := bufio.NewScanner(input)
	
	rowIdx := 0
	for scanner.Scan() {
		row := strings.Split(scanner.Text(), "")
		grid = append(grid, row)
		rowIdx++
	}

	rollsRemoved := math.MaxInt

	for rollsRemoved > 0 {
		rollsRemoved = 0

		for i := 0; i < len(grid); i++ {
			for j := 0; j < len(grid[i]); j++ {
				current := grid[i][j]
				if current == "@" && checkAdjacentPositions(&grid, i, j) {
					grid[i][j] = "."
					rollsRemoved++
					result++
				}
			}
		}
	}

	fmt.Println("Result: ", result)
}

func checkAdjacentPositions(grid *[][]string, i, j int) bool {
	adjacentRolls := 0
	
	directions := [][]int{
			{-1, -1}, {-1, 0}, {-1, 1},
            {0, -1}, {0, 1},
            {1, -1}, {1, 0}, {1, 1}}
	
	for _, direction := range directions {
		x := i + direction[0]
		y := j + direction[1]
		if isValidPosition(x, y, len(*grid), len((*grid)[0])) && (*grid)[x][y] == "@" {
			adjacentRolls++
		}
	}

	return adjacentRolls < 4
}

func isValidPosition(i, j, n, m int) bool {
	return !(i < 0 || j < 0 || i >= n || j >= m)
}