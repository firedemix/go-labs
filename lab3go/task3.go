package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"lab3go/stringutils"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите строку: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimRight(input, "\r\n")

	fmt.Printf("Перевёрнутая строка: %s\n", stringutils.Reverse(input))
}