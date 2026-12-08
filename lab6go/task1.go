package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)


func factorial(n int, wg *sync.WaitGroup) {
	defer wg.Done()
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
		time.Sleep(50 * time.Millisecond) 
	}
	fmt.Printf("[factorial] %d! = %d\n", n, result)
}


func randomNumbers(wg *sync.WaitGroup) {
	defer wg.Done()
	rand.Seed(time.Now().UnixNano())
	fmt.Print("[random] числа: ")
	for i := 0; i < 5; i++ {
		time.Sleep(70 * time.Millisecond)
		fmt.Printf("%d ", rand.Intn(100))
	}
	fmt.Println()
}


func seriesSum(n int, wg *sync.WaitGroup) {
	defer wg.Done()
	sum := 0.0
	for i := 1; i <= n; i++ {
		sum += 1.0 / float64(i)
		time.Sleep(30 * time.Millisecond)
	}
	fmt.Printf("[series] сумма гармонического ряда (n=%d) = %.6f\n", n, sum)
}

func main() {
	fmt.Println("=== Задание 1: параллельные горутины ===")
	start := time.Now()

	var wg sync.WaitGroup
	wg.Add(3)

	go factorial(10, &wg)
	go randomNumbers(&wg)
	go seriesSum(20, &wg)

	wg.Wait()
	fmt.Printf("Все горутины завершены за %v\n", time.Since(start))
}