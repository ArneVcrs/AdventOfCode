package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input, _ := os.Open("input.txt")
	defer input.Close()

	idRanges := [][]int{}
	result := 0

	scanner := bufio.NewScanner(input)

	for scanner.Scan() {
		if scanner.Text() == "" {
			break
		}

		idRange := strings.Split(scanner.Text(), "-")

		min, _ := strconv.Atoi(idRange[0])
		max, _ := strconv.Atoi(idRange[1])

		idRanges = append(idRanges, []int{min, max})
	}

	sortIds(&idRanges)
	
	mergeOverlappingRanges(&idRanges)

	for _, idRange := range idRanges {
		result += idRange[1] - idRange[0] + 1
	}

	fmt.Println("Result ", result)
}

func sortIds(ids *[][]int) {
	slices.SortFunc(*ids, func(a, b []int) int {
		if a[0] < b[0] {
			return -1
		} else if a[0] > b[0] {
			return 1
		} else {
			if a[1] < b[1] {
				return -1
			} else if a[1] > b[1] {
				return 1
			} else {
				return 0
			}
		}
	})
}

func mergeOverlappingRanges(ids *[][]int) {
	mergedRanges := [][]int{(*ids)[0]}

	for i := 1; i < len(*ids); i++ {
		lastIdx := len(mergedRanges) - 1
		
		if mergedRanges[lastIdx][0] <= (*ids)[i][0] && (*ids)[i][0] <= mergedRanges[lastIdx][1] {
			mergedRanges[lastIdx][1] = int(math.Max(float64(mergedRanges[lastIdx][1]), float64((*ids)[i][1])))
		} else {
			mergedRanges = append(mergedRanges, (*ids)[i])
		}
	}

	*ids = mergedRanges
}