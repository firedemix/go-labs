// task6/main.go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Введите целые числа через пробел:")
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(strings.ReplaceAll(line, ",", " "))
	fields := strings.Fields(line)

	nums := make([]int, 0, len(fields))
	for _, f := range fields {
		v, err := strconv.Atoi(f)
		if err != nil {
			fmt.Printf("Пропущено нечисловое значение: %s\n", f)
			continue
		}
		nums = append(nums, v)
	}
	if len(nums) == 0 {
		fmt.Println("Нет чисел для вывода.")
		return
	}

	fmt.Print("В обратном порядке: ")
	for i := len(nums) - 1; i >= 0; i-- {
		fmt.Print(nums[i])
		if i > 0 {
			fmt.Print(" ")
		}
	}
	fmt.Println()
}