package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
)

var waypoints = map[byte]int {
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func part1(instructions []byte) int {
	distanceTravelled := 0
	currentWaypoint := byte('r')

	for _, instruction := range instructions {
		currentWaypointValue := waypoints[currentWaypoint]
		nextWaypointValue := waypoints[instruction]
		if nextWaypointValue <= currentWaypointValue {
			distanceTravelled += len(waypoints) - (currentWaypointValue - nextWaypointValue)
		} else {
			distanceTravelled += nextWaypointValue - currentWaypointValue
		}
		currentWaypoint = instruction
	}
	return distanceTravelled
}

func part2(instructions []byte) int {
	slices.SortFunc(instructions, func(a, b byte) int {
		return cmp.Compare(getPriorityValue(a), getPriorityValue(b))
	})
	return part1(instructions)
}

func getPriorityValue(a byte) int {
	if a == 'r' {
		return 0
	}
	return len(waypoints) - waypoints[a]
}

func main() {
	instructions, _ := os.ReadFile("input.txt")

	fmt.Println("part1 result:", part1(slices.Clone(instructions)))
	fmt.Println("part2 result:", part2(slices.Clone(instructions)))
}