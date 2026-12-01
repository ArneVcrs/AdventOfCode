package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)


func main() {
	input, _ := os.Open("input.txt")
	defer input.Close()

	scanner := bufio.NewScanner(input)

	var counters [1000]int

	for scanner.Scan() {
		current, _ := strconv.Atoi(scanner.Text())
		
		counters[current]++

		if scanner.Err() != nil {
			fmt.Fprintln(os.Stderr, "error: ", scanner.Err())
			os.Exit(1)
		}
	}

	var id1, id2, id3 int
	var count1, count2, count3 int
	
	for id, count := range counters {
		if count > count1 && id2 != 0 && id3 != 0 {
			id1 = id
			count1 = count
		} else if count > count2 && id3 != 0 {
			id2 = id
			count2 = count
		} else if count > count3 {
			id3 = id
			count3 = count
		}
	}
	result := id1 * id2 * id3
	fmt.Println("Result:", result)
}