
package main

import (
	"fmt"
	"sort"
)

func main() {
	ages := map[string]int{
		"Анна":   25,
		"Борис":  30,
		"Виктор": 22,
	}

	
	ages["Галина"] = 28


	names := make([]string, 0, len(ages))
	for name := range ages {
		names = append(names, name)
	}
	sort.Strings(names)

	fmt.Println("Список людей и их возрастов:")
	for _, name := range names {
		fmt.Printf("%-8s — %d лет\n", name, ages[name])
	}
}