package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

var pattern = []string{"r", "o", "y", "g", "b", "v"}

func advance(currentPosition, distanceTraveled int64) (int64, int64) {
	currentPosition++
	distanceTraveled++
	if currentPosition == 6 {
		currentPosition = 0
	}
	return currentPosition, distanceTraveled
}

func part1(program []string) int64 {
	currentPosition := int64(0)
	distanceTraveled := int64(0)
	for _, waypoint := range program {
		currentPosition, distanceTraveled = advance(currentPosition, distanceTraveled)
		for pattern[currentPosition] != waypoint {
			currentPosition, distanceTraveled = advance(currentPosition, distanceTraveled)
		}
	}
	return distanceTraveled
}

var ranking = map[string]int{
	"r": 6,
	"v": 5,
	"b": 4,
	"g": 3,
	"y": 2,
	"0": 1,
}

func part2(program []string) int64 {
	slices.SortFunc(program, func(a, b string) int {
		return ranking[b] - ranking[a]
	})
	return part1(program)
}

func main() {
	f, err := os.Open("/Users/tylerhelmuth/Projects/advent-of-code/2026/2/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	program := strings.Split(string(b), "")

	fmt.Println(fmt.Sprintf("part 1 is %d", part1(program)))
	fmt.Println(fmt.Sprintf("part 2 is %d", part2(program)))
}
