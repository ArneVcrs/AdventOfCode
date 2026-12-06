package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"strings"
)

type Graph map[string]map[string]bool

func (g Graph) AddEdge(from, to string) {
	if g[from] == nil {
		g[from] = map[string]bool{}
	}
	if g[to] == nil {
		g[to] = map[string]bool{}
	}
	g[from][to] = true
	g[to][from] = true
}

func (g Graph) DeleteNode(node string) {
	for neighbour := range g[node] {
		delete(g[neighbour], node)
	}
	delete(g, node)
}

func (g Graph) FindCorner() string {
	for node, neighbours := range g {
		if len(neighbours) == 2 {
			return node
		}
	}
	return ""
}

func (g Graph) Clone() Graph {
	clone := make(Graph, len(g))
	for node, neighbours := range g {
		clone[node] = maps.Clone(neighbours)
	}
	return clone
}

func (g Graph) PruneOuterNodes() {
	var toDelete []string
	for node, neighbours := range g {
		if len(neighbours) < 4 {
			toDelete = append(toDelete, node)
		}
	}
	for _, node := range toDelete {
		g.DeleteNode(node)
	}
}

type Point struct {
	X, Y int
}

func (p Point) Add(other Point) Point { return Point{p.X + other.X, p.Y + other.Y} }
func (p Point) Sub(other Point) Point { return Point{p.X - other.X, p.Y - other.Y} }
func (p Point) Rotate90() Point       { return Point{p.Y, -p.X} }
func (p Point) FlipX() Point          { return Point{-p.X, p.Y} }

func (p Point) Orientations() [8]Point {
	return [8]Point{
		{p.X, p.Y},
		{p.Y, -p.X},
		{-p.X, -p.Y},
		{-p.Y, p.X},
		{-p.X, p.Y},
		{p.Y, p.X},
		{p.X, -p.Y},
		{-p.Y, -p.X},
	}
}

func parse(filename string) Graph {
	input, _ := os.Open(filename)
	defer input.Close()

	scanner := bufio.NewScanner(input)
	graph := Graph{}

	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), "-")
		for neighbour := range strings.SplitSeq(parts[1], ",") {
			graph.AddEdge(parts[0], neighbour)
		}
	}

	if scanner.Err() != nil {
		fmt.Fprintln(os.Stderr, "error:", scanner.Err())
		os.Exit(1)
	}

	return graph
}

func unfold(graph Graph) map[string]Point {
	start := graph.FindCorner()
	coords := map[string]Point{start: {0, 0}}

	row := []string{start}
	for curr := start; len(row) == 1 || len(graph[curr]) != 2; {
		for next := range graph[curr] {
			if _, placed := coords[next]; !placed && len(graph[next]) <= 3 {
				coords[next] = Point{len(row), 0}
				row = append(row, next)
				curr = next
				break
			}
		}
	}

	for len(row) > 0 {
		var nextRow []string
		for _, node := range row {
			for next := range graph[node] {
				if _, placed := coords[next]; !placed {
					coords[next] = coords[node].Add(Point{0, 1})
					nextRow = append(nextRow, next)
					break
				}
			}
		}
		row = nextRow
	}

	return coords
}

func align(coords map[string]Point, anchors map[string]Point, queryID string) Point {
	for dir := range 8 {
		offset := anchors["1"].Sub(coords["1"].Orientations()[dir])

		matched := true
		for id, target := range anchors {
			if coords[id].Orientations()[dir].Add(offset) != target {
				matched = false
				break
			}
		}

		if matched {
			return coords[queryID].Orientations()[dir].Add(offset)
		}
	}

	panic("no valid orientation found")
}

func part1(graph Graph) string {
	graph = graph.Clone()
	for len(graph) > 1 {
		graph.PruneOuterNodes()
	}

	for node := range graph {
		return node
	}
	
	return ""
}

func part2(graph Graph) string {
	coords := unfold(graph)

	anchors := map[string]Point{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}

	result := align(coords, anchors, "2026")
	return fmt.Sprintf("%d,%d", result.X, result.Y)
}

func main() {
	graph := parse("input.txt")

	fmt.Println("result part1:", part1(graph))
	fmt.Println("result part2:", part2(graph))
}
