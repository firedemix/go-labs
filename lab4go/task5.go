
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func readNumbers(reader *bufio.Reader) ([]float64, error) {
	line, err := reader.ReadString('\n')
	if err != nil && err.Error() != "EOF" {
		return nil, err
	}
	line = strings.TrimSpace(line)
	line = strings.ReplaceAll(line, ",", " ")
	fields := strings.Fields(line)

	nums := make([]float64, 0, len(fields))
	for _, f := range fields {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return nil, fmt.Errorf("не удалось разобрать '%s' как число", f)
		}
		nums = append(nums, v)
	}
	return nums, nil
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Введите числа через пробел (или запятую):")

	nums, err := readNumbers(reader)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	if len(nums) == 0 {
		fmt.Println("Числа не введены.")
		return
	}

	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	fmt.Printf("Введено чисел: %d\nСумма: %g\n", len(nums), sum)
}