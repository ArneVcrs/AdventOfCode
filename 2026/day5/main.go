package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const start = 0
const max = 9999

func parse(filename string) []string {
	input, _ := os.ReadFile(filename)

	buttons := strings.Split(string(input), " ")
	for i, button := range buttons {
		buttons[i] = strings.Trim(button, "[]")
	}

	return buttons
}

func sum(nums map[int]bool) int {
	sum := 0
	for num := range nums {
		sum += num
	}
	return sum
}

func applyButton(value int, button string) int {
	if len(button) == 1 {
		buttonValue, _ := strconv.Atoi(button)
		if value == 0 {
			return buttonValue
		} else {
			return value * 10 + buttonValue
		}
	} else if button[0] == '*' {
		buttonValue, _ := strconv.Atoi(string(button[1]))
		return value * buttonValue
	} else if button[0] == '/' {
		buttonValue, _ := strconv.Atoi(string(button[1]))
		return value / buttonValue
	} else if button[2] == '>' {
		strValue := fmt.Sprintf("%d", value)
		value, _ := strconv.Atoi(strings.ReplaceAll(strValue, string(button[0]), string(button[3])))
		return value
	} else if button[0] == 'o' {
		octalString := strconv.FormatInt(int64(value),8)
		value, _ := strconv.Atoi(octalString)
		return value
	} else {
		return int(value/10)
	}
}

func findReachableNumbers(buttons []string, maxDepth int)  map[int]bool {
	reachableNumbers := map[int]bool{start: true}
	frontier := []int{start}

	for step := 0; len(frontier) > 0 && (maxDepth < 0 || step < maxDepth); step++ {
		var nextFrontier []int
		for _, val := range frontier {
			for _, button := range buttons {
				nextVal := applyButton(val, button)

				if nextVal > max {
					nextVal = val
				}

				if !reachableNumbers[nextVal] {
					reachableNumbers[nextVal] = true
					nextFrontier = append(nextFrontier, nextVal)
				}
			}
		}
		frontier = nextFrontier
	}
	return reachableNumbers
}


func part1(buttons []string) int {
	reachableNumbers := findReachableNumbers(buttons,  3)

	return sum(reachableNumbers)
}

func part2(buttons []string) int {
	reachableNumbers := findReachableNumbers(buttons, -1)

	return sum(reachableNumbers)
}

func main() {
	buttons := parse("input.txt")

	fmt.Println("result part1:", part1(buttons))
	fmt.Println("result part2:", part2(buttons))
}