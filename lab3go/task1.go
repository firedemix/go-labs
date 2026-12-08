package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lab3go/mathutils"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите целое число для вычисления факториала: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	n, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("Ошибка: необходимо ввести целое число.")
		return
	}

	result, err := mathutils.Factorial(n)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}

	fmt.Printf("Факториал %d! = %d\n", n, result)
}