package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
)

type Entry struct {
	id, count int
}

func parse(filename string) []Entry {
	input, _ := os.Open(filename)
	defer input.Close()

	scanner := bufio.NewScanner(input)

	var counters [1000]int

	for scanner.Scan() {
		current, _ := strconv.Atoi(scanner.Text())

		counters[current]++
	}
	if scanner.Err() != nil {
		fmt.Fprintln(os.Stderr, "error: ", scanner.Err())
		os.Exit(1)
	}

	var entries []Entry

	for id, count := range counters {
		if count > 0 {
			entries = append(entries, Entry{id, count})
		}
	}

	return entries
}

func part1(entries []Entry) int {
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Compare(b.count, a.count)
	})

	return entries[0].id * entries[1].id * entries[2].id
}

func part2(entries []Entry) int {
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Compare(a.count, b.count)
	})

	return entries[0].id * entries[1].id * entries[2].id
}

func main() {
	counters := parse("input.txt")

	fmt.Println("Part 1 Result:", part1(counters))
	fmt.Println("Part 2 Result:", part2(counters))
}