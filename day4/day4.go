package main

import (
	"fmt"
	"os"
	"strings"
)

func lengthOfNewCode(oldCode string) int {
	length := 1
	for ; length <= len(oldCode); length++ {
		newCode := make([]rune, length)
		consistent := true
		for i, char := range oldCode {
			if char != '?' {
				if newCode[i%length] != 0 && newCode[i%length] != char {
					consistent = false
					break
				}
				newCode[i%length] = char
			}
		}
		if consistent {
			break
		}
	}
	return length
}
func main() {
	file, _ := os.ReadFile("input.txt")
	input := strings.TrimSpace(string(file))
	count := 0

	fmt.Println("Part 1:")
	for _, oldCode := range strings.Split(input, "\n") {
		count += lengthOfNewCode(oldCode)
	}
	fmt.Println(count)

	fmt.Println("Part 2:")
	fmt.Println(lengthOfNewCode(strings.ReplaceAll(input, "\n", "")))
}
