package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

const (
	max = 100
)

func main() {
	input, err := os.Open("input.txt")
	if err != nil {
		log.Fatal("failed to open input file")
	}
	defer input.Close()

	count := 0
	current := 50
	
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := scanner.Text()
		
		direction := string(line[0])
		amount, err := strconv.Atoi(line[1:])
		if err != nil {
			fmt.Println("error while converting amount to integer")
		}

		for range amount {
			switch direction {
			case "R":
				current++
			case "L":
				current--
			}

			current %= max

			if current == 0 {
				count++
			}
		}
	}

	fmt.Println("Result: ", count)
}
