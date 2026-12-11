package day7

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Position struct {
	X int
	Y int
	// Motivation here is we don't want to deal with "untangling" coordinates while parsing the input.
	// This lets us unwind "between" and relative coordinates at read time and reify it into X and Y
	Derive func()
}

func parseInput(path string) map[string]Position {
	f, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	positions := make(map[string]Position)

	// Whole strategy here is to defer calculation until later, so if you have an explicit coordinate
	// we set your X/Y, if you don't we give a "derivation" function that derives until you hit a firm coord.
	for _, l := range strings.Split(string(f), "\r\n") {
		fields := strings.Fields(l)
		identifier := fields[0]

		switch fields[2] {
		case "at":
			coord := strings.Split(fields[3], ",")
			x, err := strconv.Atoi(coord[0])
			if err != nil {
				panic(err)
			}

			y, err := strconv.Atoi(coord[1])
			if err != nil {
				panic(err)
			}

			positions[identifier] = Position{
				X:      x,
				Y:      y,
				Derive: nil,
			}
		case "between":
			d1 := fields[3]
			d2 := fields[5]

			positions[identifier] = Position{
				Derive: func() {
					p1 := positions[d1]
					p2 := positions[d2]
					if p1.Derive != nil {
						p1.Derive()
					}
					if p2.Derive != nil {
						p2.Derive()
					}

					newX := (p1.X + p2.X) / 2
					newY := (p1.Y + p2.Y) / 2

					fmt.Printf("[%s] %d,%d\n", identifier, newX, newY)

					positions[identifier] = Position{
						X:      newX,
						Y:      newY,
						Derive: nil,
					}
				},
			}
		default:
			// it's a relative coordinate
			coord := strings.Split(fields[2], ",")

			derivedX, err := strconv.Atoi(coord[0][1:])
			if err != nil {
				panic(err)
			}
			derivedY, err := strconv.Atoi(coord[1][1:])
			if err != nil {
				panic(err)
			}

			if string(coord[0][0]) == "-" {
				derivedX *= -1
			}
			if string(coord[1][0]) == "-" {
				derivedY *= -1
			}

			positions[identifier] = Position{
				Derive: func() {
					goal := fields[4]

					if positions[goal].Derive != nil {
						positions[goal].Derive()
					}

					newX := positions[goal].X + derivedX
					newY := positions[goal].Y + derivedY

					fmt.Printf("[%s] %d,%d\n", identifier, newX, newY)
					positions[identifier] = Position{
						X:      newX,
						Y:      newY,
						Derive: nil,
					}
				},
			}
		}
	}

	return positions
}

func Part1(path string) [2]int {
	input := parseInput(path)

	input["SHOVEL"].Derive()
	shovel := input["SHOVEL"]

	return [2]int{shovel.X, shovel.Y}
}

// State of the world here is that not every instruction is "on the left". In other words,
// some elements are purely derived in "reverse". So we need a way of dealing with that.
// Also, some elements have multiple entries.
func Part2(path string) [2]int {
	input := parseInput(path)

	/*
		input["SHOVEL"].Derive()
		shovel := input["SHOVEL"]
	*/

	input["X"].Derive()
	x := input["X"]

	fmt.Printf("%+v\n", input)

	return [2]int{x.X, x.Y}
}
