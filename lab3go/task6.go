package main

import "fmt"

func longestString(items []string) string {
	if len(items) == 0 {
		return ""
	}
	longest := items[0]
	for _, s := range items[1:] {
		if len([]rune(s)) > len([]rune(longest)) {
			longest = s
		}
	}
	return longest
}

func main() {
	words := []string{"Go", "программирование", "код", "разработка", "IT"}
	fmt.Println("Самая длинная строка:", longestString(words))
}