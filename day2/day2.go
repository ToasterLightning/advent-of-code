package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	file, _ := os.ReadFile("input.txt")
	input := strings.TrimSpace(string(file))

	cur := 0
	for _, char := range input {
		offset := strings.IndexRune("roygbv", char) - (cur % 6)
		if offset <= 0 {
			offset += 6
		}
		cur += offset
	}
	fmt.Println(cur)
}
