package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func part1(_ []byte) int64 {
	return 0
}

func part2() int64 {
	return 0
}

func main() {
	f, err := os.Open("/Users/tylerhelmuth/Projects/advent-of-code/2026/1/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(fmt.Sprintf("part 1 is %d", part1(b)))
	fmt.Println(fmt.Sprintf("part 2 is %d", part2()))
}
