// task3/main.go
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func printMap(ages map[string]int) {
	if len(ages) == 0 {
		fmt.Println("  (карта пуста)")
		return
	}
	names := make([]string, 0, len(ages))
	for n := range ages {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Printf("  %-8s — %d\n", n, ages[n])
	}
}

func main() {
	ages := map[string]int{
		"Анна":   25,
		"Борис":  30,
		"Виктор": 22,
		"Галина": 28,
	}

	fmt.Println("Исходная карта:")
	printMap(ages)

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите имя для удаления: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	if _, ok := ages[name]; ok {
		delete(ages, name)
		fmt.Printf("Запись '%s' удалена.\n", name)
	} else {
		fmt.Printf("Запись '%s' не найдена.\n", name)
	}

	fmt.Println("Карта после удаления:")
	printMap(ages)
}