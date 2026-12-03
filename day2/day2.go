package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	file, _ := os.ReadFile("input.txt")
	input := strings.TrimSpace(string(file))

	counter := make(map[rune]int)
	cur := 0

	for _, char := range input {
		offset := strings.IndexRune("roygbv", char) - (cur % 6)
		if offset <= 0 {
			offset += 6
		}
		cur += offset

		counter[char] += 1
	}

	fmt.Println("Part 1:")
	fmt.Println(cur)

	fmt.Println("Part 2:")
	cur = 0
	for _, char := range "rvbgyo" {
		if counter[char] > 0 {
			offset := strings.IndexRune("roygbv", char) - (cur % 6)
			if offset <= 0 {
				offset += 6
			}
			cur += offset
			cur += (counter[char] - 1) * 6
		}
	}
	fmt.Println(counter)
	fmt.Println(cur)

}
