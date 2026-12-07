package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Point struct {
	X, Y int
}

func (p1 Point) Middle(p2 Point) Point {
	x := (p1.X + p2.X) / 2
	y := (p1.Y + p2.Y) / 2
	return Point{x, y}
}

func (p Point) Move(dx, dy int) Point {
	return Point{p.X + dx, p.Y + dy}
}

func parse(filename string) map[string][]string {
	input, _ := os.Open(filename)

	locations := map[string][]string{}

	scanner := bufio.NewScanner(input)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, " ", 2)
		locations[parts[0]] = strings.Fields(parts[1])
	}
	
	if scanner.Err() != nil {
		fmt.Fprintln(os.Stderr, "error:", scanner.Err())
		os.Exit(1)
	}

	return locations
}

func findLocation(location string, locations map[string][]string, knownLocations map[string]Point) Point {
	if point, ok := knownLocations[location]; ok {
		return point
	}

	instruction := locations[location]

	var point Point

	switch {
	case slices.Contains(instruction, "at"):
		coords := strings.Split(instruction[2], ",")
		x, _ := strconv.Atoi(coords[0])
		y, _ := strconv.Atoi(coords[1])
		point = Point{x, y}
	case slices.Contains(instruction, "from"):
		coords := strings.Split(instruction[1], ",")
		dx, _ := strconv.Atoi(coords[0])
		dy, _ := strconv.Atoi(coords[1])
		otherPoint := findLocation(instruction[3], locations, knownLocations)
		point = otherPoint.Move(dx, dy)
	case slices.Contains(instruction, "between"):
		p1 := findLocation(instruction[2], locations, knownLocations)
		p2 := findLocation(instruction[4], locations, knownLocations)
		point = p1.Middle(p2)
	default:
		panic("unknown instruction")
	}

	knownLocations[location] = point
	return point
}

func part1(locations map[string][]string) string {
	knownLocations := map[string]Point{}

	shovel := findLocation("SHOVEL", locations, knownLocations)

	return fmt.Sprintf("%d,%d", shovel.X, shovel.Y)
}

func part2() string {
	return "0,0"
}

func main() {
	locations := parse("input.txt")

	fmt.Println("result part1:", part1(locations))
	fmt.Println("result part2:", part2())
}