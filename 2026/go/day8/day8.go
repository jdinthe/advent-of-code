package day8

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Manifest struct {
	Seed           string
	PasswordStart  int
	PasswordLength int
}

func parseInput(path string) *Manifest {
	f, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	splits := strings.Split(string(f), "\r\n")

	seed := strings.Fields(splits[0])[1]
	passwordStartField := strings.Fields(splits[1])[2]
	passwordLenField := strings.Fields(splits[2])[2]

	passwordStart, err := strconv.Atoi(passwordStartField)
	if err != nil {
		panic(err)
	}

	passwordLen, err := strconv.Atoi(passwordLenField)
	if err != nil {
		panic(err)
	}

	return &Manifest{
		Seed:           seed,
		PasswordStart:  passwordStart,
		PasswordLength: passwordLen,
	}
}

func Part1(path string) string {
	manifest := parseInput(path)

	fmt.Printf("%+v\n", manifest)

	goal := manifest.PasswordStart + manifest.PasswordLength
	seed := manifest.Seed
	iterator := strings.Split(seed, "")

	addendumLength := 1
	for i := 0; len(iterator) < goal; i++ {
		addendum := iterator[i : i+addendumLength]
		for j := len(addendum) - 1; j >= 0; j-- {
			iterator = append(iterator, addendum[j])
		}
		addendumLength++
	}

	password := iterator[manifest.PasswordStart-1 : manifest.PasswordStart+manifest.PasswordLength-1]

	return strings.Join(password, "")
}

func Part2(path string) string {
	return ""
}
