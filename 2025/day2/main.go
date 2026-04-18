package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, _ := os.ReadFile("input.txt")
	
	result := 0

	for numberRange := range strings.SplitSeq(string(input), ",") {
		numberRangeParts := strings.Split(numberRange, "-")
		minStr, maxStr := numberRangeParts[0], numberRangeParts[1]

		min, _ := strconv.Atoi(minStr)

		max, _ := strconv.Atoi(maxStr)

		for min <= max {

			current := fmt.Sprint(min)
			length := len(current)

			for i := 1; i <= length / 2; i++ {
				if length % i != 0 {
					continue
				}

				new := strings.Repeat(current[:i], length / i)
				if new == current {
					result += min
					break
				}

			}

			min++
		}
	}
	fmt.Println("Result", result)
}