package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

type coord struct {
	row, col int
}

func isASquare(grid [][]string, leftCorner, rightCorner coord) bool {
	distance := rightCorner.col - leftCorner.col
	if leftCorner.row+distance > len(grid)-1 {
		return false
	}
	return grid[leftCorner.row+distance][leftCorner.col] == "#" && grid[rightCorner.row+distance][rightCorner.col] == "#"
}

func part1(grid [][]string) int {
	numSquares := 0
	for row := 0; row < len(grid); row++ {
		for col := 0; col < len(grid[row]); col++ {
			if grid[row][col] == "#" {
				for col2 := col + 1; col2 < len(grid[row]); col2++ {
					// found a pair
					if grid[row][col2] == "#" {
						leftCoord := coord{row: row, col: col}
						rightCoord := coord{row: row, col: col2}
						if isASquare(grid, leftCoord, rightCoord) {
							numSquares++
						}
					}
				}
			}
		}
	}
	return numSquares
}

func isARotatedSquare(grid [][]string, leftCorner, rightCorner coord) bool {
	xDistance := rightCorner.col - leftCorner.col
	yDistance := rightCorner.row - leftCorner.row

	if (leftCorner.row+xDistance > len(grid)-1) || leftCorner.col-yDistance < 0 || rightCorner.row+xDistance > len(grid)-1 || rightCorner.col-yDistance < 0 {
		return false
	}

	return grid[leftCorner.row+xDistance][leftCorner.col-yDistance] == "#" && grid[rightCorner.row+xDistance][rightCorner.col-yDistance] == "#"
}

func part2(grid [][]string) int {
	numSquares := 0
	for row := 0; row < len(grid); row++ {
		for col := 0; col < len(grid[row]); col++ {
			if grid[row][col] == "#" {
				for row2 := row; row2 < len(grid); row2++ {
					for col2 := col + 1; col2 < len(grid[row]); col2++ {
						// found a pair
						if grid[row2][col2] == "#" {
							leftCoord := coord{row: row, col: col}
							rightCoord := coord{row: row2, col: col2}
							if isARotatedSquare(grid, leftCoord, rightCoord) {
								numSquares++
							}
						}
					}
				}
			}
		}
	}
	return numSquares
}

func main() {
	f, err := os.Open("/Users/tylerhelmuth/Projects/advent-of-code/2026/3/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}

	lines := strings.Split(string(b), "\n")

	grid := make([][]string, 0)

	for _, line := range lines {
		row := make([]string, len(line))
		for i, r := range line {
			row[i] = string(r)
		}
		grid = append(grid, row)
	}

	fmt.Println(fmt.Sprintf("part 1 is %d", part1(grid)))
	fmt.Println(fmt.Sprintf("part 2 is %d", part2(grid)))
}
