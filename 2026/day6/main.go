package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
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
	for neighbor := range g[node] {
		delete(g[neighbor], node)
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

func (g Graph) GetNeighbours(node string) []string {
	return slices.Collect(maps.Keys(g[node]))
}

func (g Graph) Clone() Graph {
	clone := make(Graph, len(g))
	for node, neighbors := range g {
		clone[node] = maps.Clone(neighbors)
	}
	return clone
}

type Point struct {
	X, Y int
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

func pruneOuterNodes(graph Graph) Graph {
	toDelete := []string{}

	for node, neighbours := range graph {
		if len(neighbours) < 4 {
			toDelete = append(toDelete, node)
		}
	}

	for _, node := range toDelete {
		graph.DeleteNode(node)
	}

	return graph
}

func unfold(graph Graph) map[string]Point {
	coords := map[string]Point{}

	startCorner := graph.FindCorner()
	coords[startCorner] = Point{0, 0}

	neighbours := graph.GetNeighbours(startCorner)
	coords[neighbours[0]] = Point{1, 0}

	row := []string{startCorner, neighbours[0]}
	curr := neighbours[0]
	for len(graph[curr]) != 2 {
		for _, next := range graph.GetNeighbours(curr) {
			if _, placed := coords[next]; !placed && len(graph[next]) <= 3 {
				coords[next] = Point{coords[curr].X + 1, coords[curr].Y}
				curr = next
				row = append(row, next)
				break
			}
		}
	}

	for {
		nextRow := []string{}
		for _, node := range row {
			for _, next := range graph.GetNeighbours(node) {
				if _, placed := coords[next]; !placed {
					coords[next] = Point{coords[node].X, coords[node].Y + 1}
					nextRow = append(nextRow, next)
					break
				}
			}
		}
		if len(nextRow) == 0 {
			break
		}
		row = nextRow
	}

	return coords
}

func transform(p Point, dir int) Point {
	if dir >= 4 {
		p.X = -p.X
	}

	for i := 0; i < dir%4; i++ {
		p = Point{p.Y, -p.X}
	}
	return p
}

func align(coords map[string]Point, t1, t2, t3 Point, queryID string) Point {
	for dir := range 8 {
		p1 := transform(coords["1"], dir)
		p2 := transform(coords["2"], dir)
		p3 := transform(coords["3"], dir)

		dx := t1.X - p1.X
		dy := t1.Y - p1.Y

		if p2.X+dx == t2.X && p2.Y+dy == t2.Y &&
			p3.X+dx == t3.X && p3.Y+dy == t3.Y {
			target := transform(coords[queryID], dir)
			return Point{target.X + dx, target.Y + dy}
		}
	}

	panic("no valid orientation found")
}

func part1(graph Graph) string {
	graph = graph.Clone()
	for len(graph) > 1 {
		graph = pruneOuterNodes(graph)
	}

	return slices.Collect(maps.Keys(graph))[0]
}

func part2(graph Graph) string {
	coords := unfold(graph)

	result := align(
		coords,
		Point{47, 30},
		Point{29, 59},
		Point{56, 35},
		"2026",
	)
	

	return fmt.Sprintf("%d,%d", result.X, result.Y)
}

func main() {
	graph := parse("input.txt")

	fmt.Println("result part1:", part1(graph))
	fmt.Println("result part2:", part2(graph))
}