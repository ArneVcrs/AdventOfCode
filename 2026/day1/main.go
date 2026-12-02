package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Entry struct {
	id, count int
}

func parse(filename string) [1000]int {
	input, _ := os.Open(filename)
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

	return counters
}

func part1(counters [1000]int) int {
	top3 := [3]Entry{}

	for id, count := range counters {
		if count > top3[0].count {
			top3[2] = top3[1]
			top3[1] = top3[0]
			top3[0] = Entry{id, count}
		} else if count > top3[1].count {
			top3[2] = top3[1]
			top3[1] = Entry{id, count}
		} else if count > top3[2].count {
			top3[2] = Entry{id, count}
		}
	}

	return top3[0].id * top3[1].id * top3[2].id
}

func part2(counters [1000]int) int {
	top3 := [3]Entry{
		{count: 1000},
		{count: 1000},
		{count: 1000},
	}

	for id, count := range counters {
		if count == 0 {
			continue
		}
		if count < top3[0].count {
			top3[2] = top3[1]
			top3[1] = top3[0]
			top3[0] = Entry{id, count}
		} else if count < top3[1].count {
			top3[2] = top3[1]
			top3[1] = Entry{id, count}
		} else if count < top3[2].count {
			top3[2] = Entry{id, count}
		}
	}

	return top3[0].id * top3[1].id * top3[2].id
}

func main() {
	counters := parse("input.txt")

	fmt.Println("Part 1 Result:", part1(counters))
	fmt.Println("Part 2 Result:", part2(counters))
}