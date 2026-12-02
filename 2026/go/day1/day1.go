package day1

import (
	"os"
	"slices"
	"strconv"
	"strings"
)

func parseInput(path string) []int {
	f, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	parsed := make([]int, 0)
	for l := range strings.Lines(string(f)) {
		l = strings.TrimSpace(l)
		n, err := strconv.Atoi(l)
		if err != nil {
			panic(err)
		}
		parsed = append(parsed, n)
	}

	return parsed
}

func Part1(path string) int {
	flatCounts := common(path)

	return flatCounts[0][0] * flatCounts[1][0] * flatCounts[2][0]
}

func Part2(path string) int {
	flatCounts := common(path)

	return flatCounts[len(flatCounts)-1][0] * flatCounts[len(flatCounts)-2][0] * flatCounts[len(flatCounts)-3][0]
}

func common(path string) [][]int {
	vals := parseInput(path)

	counts := make(map[int]int, 0)
	for _, val := range vals {
		if _, ok := counts[val]; !ok {
			counts[val] = 0
		}

		counts[val]++
	}

	flatCounts := make([][]int, 0)
	for num, count := range counts {
		flat := []int{num, count}
		flatCounts = append(flatCounts, flat)
	}

	// Backwards but we're using descending order for simplicity (simplicity was eliminated once part 2 showed up)
	slices.SortFunc(flatCounts, func(a, b []int) int {
		if a[1] < b[1] {
			return 1
		} else if a[1] > b[1] {
			return -1
		}

		return 0
	})

	return flatCounts
}
