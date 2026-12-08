package main

import (
	"fmt"
	"sync"
)

func run(counter *int, wg *sync.WaitGroup, mu *sync.Mutex, useMutex bool) {
	defer wg.Done()
	for i := 0; i < 10000; i++ {
		if useMutex {
			mu.Lock()
			*counter++
			mu.Unlock()
		} else {
			*counter++ 
		}
	}
}

func main() {
	fmt.Println("=== Задание 4: мьютексы ===")

	const goroutines = 10
	var wg sync.WaitGroup
	var mu sync.Mutex

	
	counter := 0
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go run(&counter, &wg, &mu, false)
	}
	wg.Wait()
	fmt.Printf("Без мьютекса: ожидалось %d, получено %d (гонка данных)\n",
		goroutines*10000, counter)

	
	counter = 0
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go run(&counter, &wg, &mu, true)
	}
	wg.Wait()
	fmt.Printf("С мьютексом:  ожидалось %d, получено %d (корректно)\n",
		goroutines*10000, counter)
}