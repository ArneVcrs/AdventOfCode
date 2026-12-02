package main

import (
	"fmt"
	"os"
)

var waypoints = map[string]int {
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func part1(instructions []byte) int {
	distanceTravelled := 0
	currentWaypoint := "r"

	for _, instruction := range instructions {
		currentWaypointValue := waypoints[string(currentWaypoint)]
		nextWaypointValue := waypoints[string(instruction)]
		if nextWaypointValue <= currentWaypointValue {
			distanceTravelled += 6 - (currentWaypointValue - nextWaypointValue)
		} else {
			distanceTravelled += nextWaypointValue - currentWaypointValue
		}
		currentWaypoint = string(instruction)
	}
	return distanceTravelled
}

func part2() int {
	return 0
}

func main() {
	instructions, _ := os.ReadFile("input.txt")

	fmt.Println("part1 result:", part1(instructions))
}