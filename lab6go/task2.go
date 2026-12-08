package main

import "fmt"

func generateFibonacci(n int, ch chan<- int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a
		a, b = b, a+b
	}
	close(ch)
}

func main() {
	fmt.Println("=== Задание 2: каналы и close() ===")

	ch := make(chan int)

	go generateFibonacci(10, ch)

	for num := range ch {
		fmt.Println("Получено число Фибоначчи:", num)
	}

	fmt.Println("Канал закрыт, чтение завершено.")
}