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

	splitCount := 0

	grid := [][]string{}

	for scanner.Scan() {
		grid = append(grid, strings.Split(scanner.Text(), ""))
	}

	for row := 0; row < len(grid); row++ {
		for col := 0; col < len(grid[0]); col++ {
			switch grid[row][col] {
			case "S":
				grid[row+1][col] = "|"
			case "^":
				if grid[row-1][col] == "|" {
					splitCount++
					grid[row][col-1] = "|"
					grid[row][col+1] = "|"
				}
			case ".":
				if row - 1 > 0 && grid[row-1][col] == "|" {
					grid[row][col] = "|"
				} 
			}
		}
	}

	fmt.Println("Result", splitCount)
}