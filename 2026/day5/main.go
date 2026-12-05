package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const start = 0
const maxValue = 9999

type Button func(int) int

func parse(filename string) []Button {
	input, _ := os.ReadFile(filename)

	buttonStrings := strings.Fields(string(input))
	var buttons []Button

	for _, buttonString := range buttonStrings {
		buttonString = strings.Trim(buttonString, "[]")
		buttons = append(buttons, parseButton(buttonString))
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

func parseButton(buttonString string) Button {
	switch {
	case len(buttonString) == 1:
		buttonValue, _ := strconv.Atoi(buttonString)
		return func(value int) int {
			return value * 10 + buttonValue
		}
	case strings.HasPrefix(buttonString, "*"):
		buttonValue, _ := strconv.Atoi(string(buttonString[1]))
		return func(value int) int {
			return value * buttonValue
		}

	case strings.HasPrefix(buttonString, "/"):
		buttonValue, _ := strconv.Atoi(string(buttonString[1]))
		return func(value int) int {
			return value / buttonValue
		}
	case strings.Contains(buttonString, "->"):
		from := string(buttonString[0])
		to := string(buttonString[3])
		return func(value int) int {
			strValue := strconv.Itoa(value)
			value, _ = strconv.Atoi(strings.ReplaceAll(strValue, from, to))
			return value	
		}
	case buttonString == "oct":
		return func(value int) int {
			octalString := strconv.FormatInt(int64(value),8)
			value, _ = strconv.Atoi(octalString)
			return value	
		}
	case buttonString == "bksp":
		return func(value int) int {
			return value / 10
		}
	default:
		panic("Unknown button: " + buttonString)
	}
}

func findReachableNumbers(buttons []Button, maxDepth int)  map[int]bool {
	reachableNumbers := map[int]bool{start: true}
	frontier := []int{start}

	for step := 0; len(frontier) > 0 && (maxDepth < 0 || step < maxDepth); step++ {
		var nextFrontier []int
		for _, val := range frontier {
			for _, button := range buttons {
				nextVal := button(val)

				if nextVal > maxValue {
					continue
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


func part1(buttons []Button) int {
	reachableNumbers := findReachableNumbers(buttons,  3)

	return sum(reachableNumbers)
}

func part2(buttons []Button) int {
	reachableNumbers := findReachableNumbers(buttons, -1)

	return sum(reachableNumbers)
}

func main() {
	buttons := parse("input.txt")

	fmt.Println("result part1:", part1(buttons))
	fmt.Println("result part2:", part2(buttons))
}