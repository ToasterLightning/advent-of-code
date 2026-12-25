package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	file, _ := os.ReadFile("input.txt")
	input := strings.TrimSpace(string(file))
	count := 0
	for _, code := range strings.Split(input, "\n") {
		length := 1
		for ; length <= len(code); length++ {
			newCode := make([]rune, length)
			consistent := true
			for i, char := range code {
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
		count += length
	}
	fmt.Println(count)
}
