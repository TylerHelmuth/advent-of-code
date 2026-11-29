package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func area(coord1, coord2 []string) float64 {
	x1, _ := strconv.Atoi(coord1[0])
	y1, _ := strconv.Atoi(coord1[1])
	x2, _ := strconv.Atoi(coord2[0])
	y2, _ := strconv.Atoi(coord2[1])
	return (math.Abs(float64(x2-x1)) + 1) * (math.Abs(float64(y2-y1)) + 1)
}

func part1(lines []string) float64 {
	largestArea := 0.0
	for i := 0; i < len(lines); i++ {
		coord1 := strings.Split(lines[i], ",")
		for j := i + 1; j < len(lines); j++ {
			coord2 := strings.Split(lines[j], ",")
			a := area(coord1, coord2)
			if a > largestArea {
				largestArea = a
			}
		}
	}
	return largestArea
}

func checkEdgesInBounds(corners []tile, tilesInLoop map[tile]bool, finalBoundaries map[int]map[int]bool) bool {
	for _, corner := range corners {

		_, ok := tilesInLoop[corner]

		if !ok {
			boundaries := finalBoundaries[corner.y]
			count := 0
			for b, _ := range boundaries {
				if b < corner.x {
					count++
				}
			}
			if count%2 == 0 {
				return false
			}
		}
	}
	return true
}

func part2(redTiles []tile) float64 {
	tilesInLoop := make(map[tile]bool)
	for i := 0; i < len(redTiles); i++ {
		tilesInLoop[redTiles[i]] = true
	}

	for i := 0; i < len(redTiles); i++ {
		tile1 := redTiles[i]
		for j := i + 1; j < len(redTiles); j++ {
			tile2 := redTiles[j]
			if tile1.x == tile2.x {
				smallestY := tile1.y
				if tile2.y < smallestY {
					smallestY = tile2.y
				}
				for n := 1; n < int(math.Abs(float64(tile1.y-tile2.y))); n++ {
					greenTile := tile{
						x:            tile1.x,
						y:            smallestY + n,
						verticalEdge: true,
					}
					tilesInLoop[greenTile] = true
				}
			}
			if tile1.y == tile2.y {
				smallestX := tile1.x
				if tile2.x < smallestX {
					smallestX = tile2.x
				}
				for n := 1; n < int(math.Abs(float64(tile1.x-tile2.x))); n++ {
					greenTile := tile{
						x: smallestX + n,
						y: tile1.y,
					}
					tilesInLoop[greenTile] = true
				}
			}
		}
	}

	rowBoundaries := make(map[int]map[int]bool)
	for tileInLoop, _ := range tilesInLoop {
		if tileInLoop.verticalEdge {
			xCoords, ok := rowBoundaries[tileInLoop.y]
			if !ok {
				rowBoundaries[tileInLoop.y] = map[int]bool{
					tileInLoop.x: true,
				}
			} else {
				xCoords[tileInLoop.x] = true
			}
		}
	}

	simpleTilesInLoop := make(map[tile]bool)
	for tileInLoop, _ := range tilesInLoop {
		simpleTilesInLoop[tile{
			x: tileInLoop.x,
			y: tileInLoop.y,
		}] = true
	}

	//finalBoundaries := make(map[int]map[int]bool)
	//for row, boundaries := range rowBoundaries {
	//	finalBoundaries[row] = make(map[int]bool)
	//	for i := 0; i < len(boundaries); i++ {
	//		if i == 0 || i == len(boundaries)-1 {
	//			finalBoundaries[row][boundaries[i]] = true
	//			continue
	//		}
	//		if boundaries[i] == boundaries[i-1]+1 {
	//			continue
	//		}
	//		finalBoundaries[row][boundaries[i]] = true
	//	}
	//}

	largestArea := 0.0
	//var tileA, tileB tile

	for i := 0; i < len(redTiles); i++ {
		tile1 := redTiles[i]
		for j := i + 1; j < len(redTiles); j++ {
			tile2 := redTiles[j]
			a := (math.Abs(float64(tile2.x-tile1.x)) + 1) * (math.Abs(float64(tile2.y-tile1.y)) + 1)
			if a < largestArea {
				continue
			}

			leftTile := tile1
			rightTile := tile2
			if tile2.x < tile1.x {
				leftTile = tile2
				rightTile = tile1
			}

			corners := []tile{
				tile1,
				tile2,
				{
					x: rightTile.x,
					y: leftTile.y,
				},
				{
					x: leftTile.x,
					y: rightTile.y,
				},
			}

			//leftTile := tile1
			//rightTile := tile2
			//if tile2.x < tile1.x {
			//	leftTile = tile2
			//	rightTile = tile1
			//}

			//edges := make(map[tile]bool)
			//if leftTile.y < rightTile.y {
			//	for k := leftTile.y; k <= rightTile.y; k++ {
			//		l := tile{
			//			x: leftTile.x,
			//			y: k,
			//		}
			//		r := tile{
			//			x: rightTile.x,
			//			y: k,
			//		}
			//		edges[l] = true
			//		edges[r] = true
			//	}
			//	for k := leftTile.x; k <= rightTile.x; k++ {
			//		t := tile{
			//			x: k,
			//			y: leftTile.y,
			//		}
			//		b := tile{
			//			x: k,
			//			y: rightTile.y,
			//		}
			//		edges[t] = true
			//		edges[b] = true
			//	}
			//}
			//
			//if leftTile.y > rightTile.y {
			//	for k := rightTile.y; k <= leftTile.y; k++ {
			//		l := tile{
			//			x: leftTile.x,
			//			y: k,
			//		}
			//		r := tile{
			//			x: rightTile.x,
			//			y: k,
			//		}
			//		edges[l] = true
			//		edges[r] = true
			//	}
			//	for k := leftTile.x; k <= rightTile.x; k++ {
			//		t := tile{
			//			x: k,
			//			y: rightTile.y,
			//		}
			//		b := tile{
			//			x: k,
			//			y: leftTile.y,
			//		}
			//		edges[t] = true
			//		edges[b] = true
			//	}
			//}

			//fmt.Println(edges)

			if checkEdgesInBounds(corners, simpleTilesInLoop, rowBoundaries) {
				if a > largestArea {
					largestArea = a
					//tileA = tile1
					//tileB = tile2
				}
			}
		}
	}

	//println(fmt.Sprintf("%v, %v", tileA, tileB))

	return largestArea
}

type tile struct {
	x, y         int
	verticalEdge bool
}

func main() {
	f, err := os.Open("/Users/tylerhelmuth/Projects/advent-of-code/2025/9/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")

	//fmt.Println(fmt.Sprintf("part 1 largest area rectangle is %f", part1(lines)))

	redTiles := make([]tile, len(lines))
	for i, l := range lines {
		nums := strings.Split(l, ",")
		x, _ := strconv.Atoi(nums[0])
		y, _ := strconv.Atoi(nums[1])
		redTiles[i] = tile{
			x:            x,
			y:            y,
			verticalEdge: true,
		}
	}

	fmt.Println(fmt.Sprintf("part 2 largest area rectangle is %f", part2(redTiles)))
}
