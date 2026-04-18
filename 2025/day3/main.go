package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	requiredDigitsAmount = 12
)

func main() {
	input, _ := os.Open("input.txt")
	defer input.Close()

	scanner := bufio.NewScanner(input)

	result := 0

	for scanner.Scan() {
		values := strings.Split(scanner.Text(), "")

		minIdx := 0
		lineResult := 0

		for remainingDigits := requiredDigitsAmount; remainingDigits > 0; remainingDigits-- {

			maxIdx := len(values) - remainingDigits 
			highestWindowValue := 0

			for j := minIdx; j <= maxIdx; j++ {
				currentValue, _ := strconv.Atoi(values[j])

				if currentValue > highestWindowValue {
					highestWindowValue = currentValue
					minIdx = j + 1
				}
			}

			lineResult *= 10
			lineResult += highestWindowValue
		}
		
		result += lineResult
	}

	fmt.Println("Result: ", result)
}

// considerations: could iterate over a slice of the array (window) with for range instead of for i