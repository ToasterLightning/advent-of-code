package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	file, _ := os.ReadFile("input.txt")
	input := strings.TrimSpace(string(file))

	buttons := []func(string) string{func(str string) string { return str }}
	for _, button := range strings.Split(strings.NewReplacer("[", "", "]", "").Replace(input), " ") {
		switch {
		case button == "oct":
			buttons = append(buttons, func(str string) string {
				num, _ := strconv.ParseInt(str, 10, 64)
				return strconv.FormatInt(num, 8)
			})
		case button == "bksp":
			buttons = append(buttons, func(str string) string {
				if len(str) == 1 {
					return "0"
				}
				return str[:len(str)-1]
			})
		case button[0] == '*':
			buttons = append(buttons, func(str string) string {
				num, _ := strconv.Atoi(str)
				multiplier, _ := strconv.Atoi(button[1:])
				return strconv.Itoa(num * multiplier)
			})
		case button[0] == '/':
			buttons = append(buttons, func(str string) string {
				num, _ := strconv.Atoi(str)
				divisor, _ := strconv.Atoi(button[1:])
				return strconv.Itoa(num / divisor)
			})
		case len(strings.Split(button, "->")) == 2:
			buttons = append(buttons, func(str string) string {
				vals := strings.Split(button, "->")
				return strings.ReplaceAll(str, vals[0], vals[1])
			})
		default:
			buttons = append(buttons, func(str string) string {
				if str == "0" {
					return button
				}
				return str + button
			})
		}
	}

	fmt.Println("Part 1:")
	answers := make(map[string]struct{})
	for _, f := range buttons {
		for _, g := range buttons {
			for _, h := range buttons {
				answers[f(g(h("0")))] = struct{}{}
			}
		}
	}
	count := 0
	for answer := range answers {
		num, _ := strconv.Atoi(answer)
		count += num
	}
	fmt.Println(count)

	fmt.Println("Part 2:")
	leftToCheck := slices.Collect(maps.Keys(answers))
	newlyFound := []string{}
	for len(leftToCheck) > 0 {
		for _, str := range leftToCheck {
			for _, button := range buttons {
				val := button(str)
				if _, ok := answers[val]; !ok && len(val) <= 4 {
					answers[val] = struct{}{}
					newlyFound = append(newlyFound, val)
				}
			}
		}
		leftToCheck, newlyFound = newlyFound, leftToCheck[:0]
	}

	count = 0
	for answer := range answers {
		num, _ := strconv.Atoi(answer)
		count += num
	}
	fmt.Println(count)
}
