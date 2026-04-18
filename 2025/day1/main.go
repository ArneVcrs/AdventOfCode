package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

const (
	max = 100
)

type AssignmentPart int

const (
	Part1 AssignmentPart = iota
	Part2
)

type State struct {
	result int
	currentPosition int
}

func main() {
	input, _ := os.Open("input.txt")
	defer input.Close()
	
	state := State{
		result: 0,
		currentPosition: 50,
	}

	algorithm := Part2

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		instructionLine := scanner.Text()

		direction := string(instructionLine[0])
		amount, _ := strconv.Atoi(instructionLine[1:])

		for range amount {
			switch direction {
			case "R":
				state.currentPosition++
			case "L":
				state.currentPosition--
			}

			state.currentPosition %= max

			if algorithm == Part2 {
				checkPosition(&state)
			}
		}

		if algorithm == Part1 {
			checkPosition(&state)
		}
		
	}
	
	fmt.Println("Result: ", state.result)
}

func checkPosition(state *State) {
	if state.currentPosition == 0 {
		state.result++
	}
}