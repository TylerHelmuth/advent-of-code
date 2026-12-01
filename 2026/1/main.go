package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type idCount struct {
	id    string
	count int64
}

func part1(ids []string) int64 {
	idsFound := make(map[string]int64)

	mostFound := idCount{
		id:    "",
		count: 0,
	}
	secondFound := idCount{
		id:    "",
		count: 0,
	}
	thirdFound := idCount{
		id:    "",
		count: 0,
	}

	for _, id := range ids {
		idsFound[id]++
		if idsFound[id] > mostFound.count {
			mostFound = idCount{
				id:    id,
				count: idsFound[id],
			}
			continue
		}
		if idsFound[id] > secondFound.count {
			secondFound = idCount{
				id:    id,
				count: idsFound[id],
			}
			continue
		}
		if idsFound[id] > thirdFound.count {
			thirdFound = idCount{
				id:    id,
				count: idsFound[id],
			}
			continue
		}
	}

	x, _ := strconv.Atoi(mostFound.id)
	y, _ := strconv.Atoi(secondFound.id)
	z, _ := strconv.Atoi(thirdFound.id)

	return int64(x) * int64(y) * int64(z)
}

func part2(ids []string) int64 {
	idsFound := make(map[string]int64)
	for _, id := range ids {
		idsFound[id]++
	}

	idCounts := make([]idCount, 0)
	for k, v := range idsFound {
		idCounts = append(idCounts, idCount{
			id:    k,
			count: v,
		})
	}

	slices.SortFunc(idCounts, func(x idCount, y idCount) int {
		return int(x.count - y.count)
	})

	x, _ := strconv.Atoi(idCounts[0].id)
	y, _ := strconv.Atoi(idCounts[1].id)
	z, _ := strconv.Atoi(idCounts[2].id)

	return int64(x) * int64(y) * int64(z)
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
	ids := strings.Split(string(b), "\n")

	fmt.Println(fmt.Sprintf("part 1 is %d", part1(ids)))
	fmt.Println(fmt.Sprintf("part 2 is %d", part2(ids)))
}
