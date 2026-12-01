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
	var count1, count2, count3 = 1000, 1000, 1000
	
	for id, count := range counters {
		if count == 0 {
			continue
		}
		if (count < count1 && id2 != 0 && id3 != 0) && (count2 <= count1 && count3 <= count1) {
			println("old1", id1, count1)
			println("new1", id, count)
			id1 = id
			count1 = count
		} else if (count < count2 && id3 != 0) && (count3 <= count2) {
			println("old2", id2, count2)
			println("new2", id, count)
			id2 = id
			count2 = count
		} else if (count < count3) {
			println("old3", id3, count3)
			println("new3", id, count)
			id3 = id
			count3 = count
		}
	}
	println(id1, count1)
	println(id2, count2)
	println(id3, count3)
	fmt.Println(counters)
	result := id1 * id2 * id3
	fmt.Println("Result:", result)
}