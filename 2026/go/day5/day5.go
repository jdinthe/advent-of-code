package day5

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseInput(path string) map[string]func(int) int {
	instructions := make(map[string]func(int) int)

	f, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	for _, field := range strings.Fields(string(f)) {
		element := field[1 : len(field)-1]

		if element == "bksp" {
			instructions[element] = GenerateBackspace()
			continue
		}

		if element == "oct" {
			instructions[element] = GenerateOctal()
			continue
		}

		if strings.Contains(element, "*") {
			multiplier := element[1:]
			v, err := strconv.Atoi(multiplier)
			if err != nil {
				panic(err)
			}
			instructions[field] = GenerateMultiplier(v)
			continue
		}

		if strings.Contains(element, "/") {
			divisor := element[1:]
			v, err := strconv.Atoi(divisor)
			if err != nil {
				panic(err)
			}

			instructions[field] = GenerateDivider(v)
			continue
		}

		if strings.Contains(element, "->") {
			r1 := element[0:1]
			r2 := element[len(element)-1:]

			instructions[field] = GenerateReplacer(r1, r2)
			continue
		}

		v, err := strconv.Atoi(element)
		if err != nil {
			panic(err)
		}
		instructions[element] = GenerateAppender(v)
	}

	return instructions
}

func GenerateMultiplier(factor int) func(int) int {
	fn := func(v int) int {
		if result := v * factor; result >= 10_000 {
			return v
		} else {
			return result
		}
	}
	return fn
}

func GenerateDivider(factor int) func(int) int {
	return func(v int) int {
		if v == 0 {
			return 0
		} else {
			return v / factor
		}
	}
}

func GenerateAppender(modifier int) func(int) int {
	fn := func(v int) int {
		if v == 0 {
			return modifier
		} else if v*10 >= 10_000 {
			return v
		} else {
			return v*10 + modifier
		}
	}

	return fn
}

func GenerateReplacer(replacee string, replacement string) func(int) int {
	fn := func(v int) int {
		converted := fmt.Sprintf("%d", v)
		replaced := strings.ReplaceAll(converted, replacee, replacement)
		v, err := strconv.Atoi(replaced)
		if err != nil {
			panic(err)
		}

		return v
	}

	return fn
}

func GenerateOctal() func(int) int {
	fn := func(v int) int {
		c, err := strconv.Atoi(fmt.Sprintf("%o", v))
		if err != nil {
			panic(err)
		}

		if c >= 10_000 {
			return v
		}

		return c
	}

	return fn
}

func GenerateBackspace() func(int) int {
	fn := func(v int) int {
		if v < 10 {
			return 0
		} else {
			converted := fmt.Sprintf("%d", v)
			converted = converted[:len(converted)-1]
			c, err := strconv.Atoi(converted)
			if err != nil {
				panic(err)
			}
			return c
		}
	}

	return fn
}

func Part1(path string) int {
	instructions := parseInput(path)
	fmt.Printf("%+v\n", instructions)

	results := make(map[int]struct{})
	for _, inst1 := range instructions {
		for _, inst2 := range instructions {
			for _, inst3 := range instructions {
				v := 0
				v = inst1(v)
				v = inst2(v)
				v = inst3(v)
				results[v] = struct{}{}
			}
		}
	}

	var total int
	for v := range results {
		total += v
	}

	return total
}

func Part2(path string) int {
	instructions := parseInput(path)
	results := make(map[int]struct{})

	var fn func(func(int) int, int)
	fn = func(op func(int) int, accumulator int) {
		result := op(accumulator)
		if _, ok := results[result]; ok {
			return
		}

		results[result] = struct{}{}
		for _, op2 := range instructions {
			fn(op2, result)
		}
	}

	for _, op := range instructions {
		fn(op, 0)
	}

	var sum int
	for result := range results {
		sum += result
	}
	return sum
}
