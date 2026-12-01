package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	file, _ := os.ReadFile("input.txt")
	input := strings.TrimSpace(string(file))

	counter := make(map[int]int)

	for _, str := range strings.Split(input, "\n") {
		num, _ := strconv.Atoi(str)
		counter[num]++
	}

	sortedCounter := make([][2]int, 0, len(counter))
	for k, v := range counter {
		sortedCounter = append(sortedCounter, [2]int{k, v})
	}
	slices.SortFunc(sortedCounter, func(a, b [2]int) int {
		return b[1] - a[1]
	})

	fmt.Println(sortedCounter[:3])
	res := 1
	for i := 0; i < 3; i++ {
		res *= sortedCounter[i][0]
	}
	fmt.Println(res)
}
