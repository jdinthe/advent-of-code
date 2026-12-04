package day3

import (
	"cmp"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

func parseInput(path string) [][]string {
	f, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	parsed := make([][]string, 0)
	for l := range strings.Lines(string(f)) {
		parsed = append(parsed, (strings.Split(strings.TrimSpace(l), "")))
	}

	return parsed
}

/*
	0,1 0,2
	1,1 1,2

	iterate from 0 to len(row)-2 (don't need last)
	same with columns

	check subsequent positions

	top left of square can start on any position except last row/col
	find all squares from each point for which the above is true

*/

func Part1(path string) int {
	input := parseInput(path)

	var squares int

	// -2 because we're going to check for squares from the top left
	// last row and column CANNOT be top left
	for y := 0; y <= len(input)-2; y++ {
		for x := 0; x <= len(input[y])-2; x++ {
			// assume this position is top left and find all squares
			if input[y][x] == "." {
				continue
			}

			// find next #
			// like basically we need a candidate here. Then we just look at our columns to see if there are already # there

			for x1 := x + 1; x1 <= len(input[y])-1; x1++ {
				if input[y][x1] == "." {
					continue
				}

				// if we're here we have a "#"
				diff := x1 - x
				if y+diff >= len(input) { // OOB
					continue
				}

				if input[y+diff][x] == "#" && input[y+diff][x1] == "#" {
					squares++
				}
			}
		}
	}

	return squares
}

type Point struct {
	y int
	x int
}

func calculateDistances(input [][]string) map[Point]map[Point]string {
	distances := make(map[Point]map[Point]string)

	for y1 := range input {
		for x1 := range input[y1] {
			if input[y1][x1] == "." {
				continue // we don't care
			}

			pointMap := make(map[Point]string)
			inPoint := Point{x: x1, y: y1}

			for y2 := range input {
				for x2 := range input {
					if input[y2][x2] == "." {
						continue // we don't care
					}

					if y1 == y2 && x1 == x2 {
						continue // it's us
					}

					comparisonPoint := Point{x: x2, y: y2}

					distance := fmt.Sprintf("%.6f", math.Sqrt(math.Pow(float64(x2-x1), 2.0)+math.Pow(float64(y2-y1), 2.0)))
					pointMap[comparisonPoint] = distance
				}
			}

			distances[inPoint] = pointMap
		}
	}

	return distances
}

func calculateDistancesInverse(input [][]string) map[Point]map[string][]Point {
	distances := make(map[Point]map[string][]Point)

	for y1 := range input {
		for x1 := range input[y1] {
			if input[y1][x1] == "." {
				continue // we don't care
			}

			pointMap := make(map[string][]Point)
			inPoint := Point{x: x1, y: y1}

			for y2 := range input {
				for x2 := range input {
					if input[y2][x2] == "." {
						continue // we don't care
					}

					if y1 == y2 && x1 == x2 {
						continue // it's us
					}

					comparisonPoint := Point{x: x2, y: y2}

					distance := fmt.Sprintf("%.6f", math.Sqrt(math.Pow(float64(x2-x1), 2.0)+math.Pow(float64(y2-y1), 2.0)))

					if _, ok := pointMap[distance]; !ok {
						pointMap[distance] = make([]Point, 0)
					}
					pointMap[distance] = append(pointMap[distance], comparisonPoint)
				}
			}

			distances[inPoint] = pointMap
		}
	}

	return distances
}

// We need this to canonicalize our set of points to ensure we don't create duplicate squares when iterating later. If we didn't do this, we would vastly overcount the number of squares
func sortPoints(points [4]Point) [4]Point {
	copied := points
	slices.SortFunc(copied[:], func(a, b Point) int {
		if c := cmp.Compare(a.x, b.x); c != 0 {
			return c
		}

		return cmp.Compare(a.y, b.y)
	})

	return copied
}

func Part2ImplB(path string) int {
	input := parseInput(path)
	distances := calculateDistancesInverse(input)

	seen := make(map[[4]Point]struct{}, 0)
	for p1, distances1 := range distances {
		for edge, points := range distances1 {
			if len(points) < 2 {
				continue // impossible for this to be a square
			}

			// now we have two points equidistant from p1.
			// we need to find another point equidistant from them where the diags also equal
			// so: calculate this diag
			// look at the edge points for those two points
			// see if that point exists in p1 ...

			for i := 0; i < len(points)-1; i++ {
				for j := i + 1; j < len(points); j++ {
					p2 := points[i]
					p3 := points[j]
					diag1 := fmt.Sprintf(
						"%.6f",
						math.Sqrt(
							math.Pow(float64(p3.x-p2.x), 2.0)+math.Pow(float64(p3.y-p2.y), 2.0),
						),
					)

					// Essentially: we now have two points that are the same distance from p1. We need to find *another* point equal distance from those two
					// points, which will be our p4. The p4 can *only* be an element that is the calculated p2/p3 diagonal from p1
					if d4s, ok := distances1[diag1]; ok {
						for _, p4 := range d4s {
							if slices.Contains(distances[p2][edge], p4) && slices.Contains(distances[p3][edge], p4) {
								sortedPoints := sortPoints([4]Point{p1, p2, p3, p4})
								seen[sortedPoints] = struct{}{}
							}
						}
					}
					// can't be a square at this point
				}
			}
		}
	}

	return len(seen)
}

// I'll leave this for posterity - this was way way way way WAY too expensive
func Part2(path string) int {
	input := parseInput(path)
	distances := calculateDistances(input)

	fmt.Printf("Calculated distances (total %d) ...\n", len(distances))

	// p1 -> p2 == p1 -> p3 - need two equal distances in this
	// p4 -> p2 == p4 -> p3
	// p1 != p4
	seen := make(map[[4]Point]struct{}, 0)
	for p1 := range distances {
		fmt.Printf("%v (%d) ", p1, len(distances[p1]))

		for p2 := range distances[p1] {
			if p2 == p1 {
				continue
			}

			for p3 := range distances[p2] {
				if p3 == p2 || p3 == p1 {
					continue
				}

				for p4 := range distances[p3] {
					if p4 == p3 || p4 == p2 || p4 == p1 {
						continue
					}

					diag1 := distances[p1][p3]
					diag2 := distances[p2][p4]

					edge1 := distances[p1][p2]
					edge2 := distances[p2][p3]
					edge3 := distances[p3][p4]
					edge4 := distances[p4][p1]

					if edge1 == edge2 && edge2 == edge3 && edge3 == edge4 && edge4 == edge1 && diag1 == diag2 {
						sortedPoints := sortPoints([4]Point{p1, p2, p3, p4})
						seen[sortedPoints] = struct{}{}
					}
				}
			}
		}
	}

	fmt.Println()

	return len(seen)
}
