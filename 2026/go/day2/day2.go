package day2

import (
	"os"
	"slices"
	"strings"
)

const (
	// Provide well defined sort order for both parts plus *value* as it will differ in P2 from sort value.
	rSortKeyP1, rSortKeyP2, rValueKey = iota, iota, iota
	oSortKeyP1, vSortKeyP2, oValueKey
	ySortKeyP1, bSortKeyP2, yValueKey
	gSortKeyP1, gSortKeyP2, gValueKey
	bSortKeyP1, ySortKeyP2, bValueKey
	vSortKeyP1, oSortKeyP2, vValueKey
)

var (
	valueForStep = map[string]int{
		"r": rValueKey,
		"o": oValueKey,
		"y": yValueKey,
		"g": gValueKey,
		"b": bValueKey,
		"v": vValueKey,
	}

	// We don't need a P1 sort map but iotas are defined anyway

	sortKeyForStepP2 = map[string]int{
		"r": rSortKeyP2,
		"o": oSortKeyP2,
		"y": ySortKeyP2,
		"g": gSortKeyP2,
		"b": bSortKeyP2,
		"v": vSortKeyP2,
	}
)

func parseInput(path string) []string {
	parsed := make([]string, 0)

	f, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	splits := strings.SplitSeq(strings.TrimSpace(string(f)), "")
	for split := range splits {
		parsed = append(parsed, split)
	}

	return parsed
}

func Part1(path string) int {
	input := parseInput(path)

	distance := 0
	current := rValueKey
	for _, i := range input {
		dest := valueForStep[i]
		if current > dest {
			distance += 6 - int(current-dest)
		} else if current < dest {
			distance += int(dest - current)
		} else {
			distance += 6
		}

		current = dest
	}

	return distance
}

func Part2(path string) int {
	input := parseInput(path)

	counts := make(map[int]int)
	distance := 0
	for _, i := range input {
		dest := valueForStep[i]
		if _, ok := counts[dest]; !ok {
			counts[dest] = 0
		}
		counts[dest]++
	}

	slices.SortFunc(input, func(m, n string) int {
		m1 := sortKeyForStepP2[m]
		n1 := sortKeyForStepP2[n]
		if m1 > n1 {
			return 1
		} else if m1 < n1 {
			return -1
		}

		return 0
	})

	input = append([]string{"r"}, input...)
	for i := 0; i < len(input)-1; i++ {
		a := valueForStep[input[i]]
		b := valueForStep[input[i+1]]
		if a == b {
			distance += 6
		} else if a < b {
			distance += int(b - a)
		} else {
			distance += 6 - int(a-b)
		}
	}

	return distance
}
