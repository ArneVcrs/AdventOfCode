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

func part1(graph Graph) string {
	for len(graph) > 1 {
		graph = pruneOuterNodes(graph)
	}

	return slices.Collect(maps.Keys(graph))[0]
}

func part2() int {
	return 0
}

func main() {
	graph := parse("input.txt")

	fmt.Println("result part1:", part1(graph))
	fmt.Println("result part2:", part2())
}
