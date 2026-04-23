package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, _ := os.Open("input.txt")
	defer input.Close()

	scanner := bufio.NewScanner(input)

	grid := [][]string{}
	maxLen := 0

	for scanner.Scan() {
		line := strings.Split(scanner.Text(), "")
		if len(line) > maxLen {
			maxLen = len(line)
		}
		grid = append(grid, line)
	}

	result := 0
	var currentNums []int
	currentOp := ""

	for i := maxLen - 1; i >= 0; i-- {
		isBlank := true
		colNumStr := ""

		for j := 0; j < len(grid); j++ {
			if i < len(grid[j]) {
				element := grid[j][i]
				if element != " " {
					isBlank = false
					if element == "+" || element == "*" {
						currentOp = element
					} else {
						colNumStr += element
					}
				}
			}
		}

		if colNumStr != "" {
			num, _ := strconv.Atoi(colNumStr)
			currentNums = append(currentNums, num)
		}

		if isBlank {
			if len(currentNums) > 0 {
				mathProblemResult := currentNums[0]
				for _, number := range currentNums[1:] {
					switch currentOp {
					case "+":
						mathProblemResult += number
					case "*":
						mathProblemResult *= number
					}
				}
				result += mathProblemResult
				currentNums = []int{}
				currentOp = ""
			}
		}
	}

	if len(currentNums) > 0 {
		mathProblemResult := currentNums[0]
		for _, number := range currentNums[1:] {
			switch currentOp {
			case "+":
				mathProblemResult += number
			case "*":
				mathProblemResult *= number
			}
		}
		result += mathProblemResult
	}

	fmt.Println("Result: ", result)
}