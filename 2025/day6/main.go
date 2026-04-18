package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	input, _ := os.Open("trial.txt")
	defer input.Close()

	scanner := bufio.NewScanner(input)

	mathProblems := [][]int{}

	for scanner.Scan() {
		line := strings.Split(scanner.Text(), " ")

		for _, number := range line {
			fmt.Println(strings.Trim(number, " "))
		}

		if len(mathProblems) == 0 {
			 
		}
	}
}