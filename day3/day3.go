package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

type Point struct {
	x int
	y int
}

func abs(x int) int {
	return max(x, -x)
}

func main() {
	file, _ := os.ReadFile("input.txt")
	input := strings.TrimSpace(string(file))

	treeSet := make(map[Point]struct{})

	for i, row := range strings.Split(input, "\n") {
		for j, char := range row {
			if char == '#' {
				treeSet[Point{i, j}] = struct{}{}
			}
		}
	}

	fmt.Println("Part 1:")
	squares := 0
	trees := slices.Collect(maps.Keys(treeSet))
	for i, tree1 := range trees {
		for j := i + 1; j < len(trees); j++ {
			tree2 := trees[j]
			if abs(tree1.x-tree2.x) == abs(tree2.y-tree1.y) {
				_, ok1 := treeSet[Point{tree1.x, tree2.y}]
				_, ok2 := treeSet[Point{tree2.x, tree1.y}]
				if ok1 && ok2 {
					squares++
				}
			}
		}
	}
	fmt.Println(squares / 2)

	squares = 0
	fmt.Println("Part 2:")
	for i, tree1 := range trees {
		for j := i + 1; j < len(trees); j++ {

			tree2 := trees[j]
			right := tree2.y - tree1.y
			down := tree2.x - tree1.x
			if (right-down)%2 == 0 {
				a := (down - right) / 2
				b := a + right
				_, ok1 := treeSet[Point{tree1.x + a, tree1.y + b}]
				_, ok2 := treeSet[Point{tree2.x - a, tree2.y - b}]
				if ok1 && ok2 {
					squares++
				}
			}
		}
	}
	fmt.Println(squares / 2)
}
