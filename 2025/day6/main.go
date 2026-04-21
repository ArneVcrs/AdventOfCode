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

	numbers := [][]int{}
	operators := []string{}

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())

		for idx, field := range fields {
			number, err := strconv.Atoi(field)
			if err != nil {
				operators = append(operators, field)
			} else {
				if idx >= len(numbers) {
					numbers = append(numbers, []int{number})
				} else {
					numbers[idx] = append(numbers[idx], number)
				}	
			}	
		}
	}

	result := 0

	for idx, mathProblem := range numbers {
		operator := operators[idx]
		mathProblemResult := mathProblem[0]
		
		for _, number := range mathProblem[1:] {
			switch operator {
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