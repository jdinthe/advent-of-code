package day6

import (
	"os"
	"slices"
	"strconv"
	"strings"
)

// Critical information here: index of the returned slice represents the actual underlying number.
// So, index 0 is meaningless, and index 47 refers to the number 47. The value is its neighbors.
// In other words, this [][]int does not itself represent a grid.
func parseInput(path string) [][]int {
	f, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(f), "\r\n")
	graph := make([][]int, len(lines))

	for _, s := range lines {
		splits := strings.Split(s, "-")

		originStr := splits[0]
		origin, err := strconv.Atoi(originStr)
		if err != nil {
			panic(err)
		}
		if origin >= len(graph) {
			for range origin - len(graph) + 1 {
				graph = append(graph, nil)
			}
		}

		destinations := make([]int, 0)
		for dStr := range strings.SplitSeq(splits[1], ",") {
			d, err := strconv.Atoi(dStr)
			if err != nil {
				panic(err)
			}
			destinations = append(destinations, d)
		}

		// Make sure we add to the existing list of dests if it exists.
		existing := graph[origin]
		if existing == nil {
			graph[origin] = []int{}
		} else {
			destinations = append(existing, destinations...)
		}

		// for each dest, we need to calculate the vertices in reverse too
		for _, d := range destinations {
			if d >= len(graph) {
				for range d - len(graph) + 1 {
					graph = append(graph, nil)
				}
			}

			reverseDestinations := graph[d]
			if reverseDestinations == nil {
				graph[d] = []int{origin}
			} else {
				if slices.Contains(reverseDestinations, origin) {
					continue
				}
				reverseDestinations = append(reverseDestinations, origin) // remember we're moving BACKWARDS here
				graph[d] = reverseDestinations
			}
		}

		graph[origin] = destinations
	}

	return graph
}

// Returns a slice of slices representing distances from each corner. The index represents that key in the map, so this
// is explicitly *not* a grid. For example, index 43 being [ 25 74 ] means 43 is in the corner (only two neighbors) and
// its neighbors are 25 and 74.
func cornerDistances(graph [][]int, corners []int) [][]int {
	distances := make([][]int, 0)

	// We're going to do BFS for every corner, the value that's the same for all 4 is the middle ...
	for _, corner := range corners {
		visited := make([]int, 0)
		queue := []int{corner}

		// Idk if this works. We need to calculate the distance to every node from every corner
		// The center is the node equidistant from all 4 corners
		distance := make([]int, len(graph)) // index = node, value = cost

		for len(queue) > 0 {
			current := queue[0]

			// This isn't right but we're close ...
			for _, neighbor := range graph[current] {
				if !slices.Contains(visited, neighbor) {
					if !slices.Contains(queue, neighbor) {
						queue = append(queue, neighbor)
					}
					distance[neighbor] = distance[current] + 1
				}
			}

			visited = append(visited, current)
			queue = queue[1:]
		}

		distances = append(distances, distance)
	}

	return distances
}

// Find the center of a grid given a set of distances. I have no idea if it's a square.
func findCenter(distances [][]int) int {
	for i := range len(distances[0]) {
		if i == 0 {
			continue
		}

		d0 := distances[0][i]
		d1 := distances[1][i]
		d2 := distances[2][i]
		d3 := distances[3][i]

		if d0 == d1 && d0 == d2 && d0 == d3 {
			return i
		}
	}

	return -1
}

// Find the corners of the given graph (only two neighbors).
func findCorners(graph [][]int) []int {
	corners := make([]int, 0, 4)

	for index, value := range graph {
		if len(value) == 2 {
			corners = append(corners, index)
		}
	}

	return corners
}

func Part1(path string) int {
	graph := parseInput(path)
	corners := findCorners(graph)
	distances := cornerDistances(graph, corners)
	center := findCenter(distances)

	return center
}

func Part2(path string) int {
	return 0
}
