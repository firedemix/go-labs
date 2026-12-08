package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("=== Задание 3: select ===")

	numberCh := make(chan int)
	parityCh := make(chan string)
	done := make(chan struct{})

	
	go func() {
		for i := 0; i < 10; i++ {
			n := rand.Intn(100)
			numberCh <- n
			time.Sleep(100 * time.Millisecond)
		}
		close(numberCh)
	}()

	
	go func() {
		for n := range numberCh {
			if n%2 == 0 {
				parityCh <- fmt.Sprintf("число %d — чётное", n)
			} else {
				parityCh <- fmt.Sprintf("число %d — нечётное", n)
			}
		}
		close(parityCh)
	}()

	
	go func() {
		for {
			select {
			case msg, ok := <-parityCh:
				if !ok {
					done <- struct{}{}
					return
				}
				fmt.Println("[select] получено:", msg)
			case <-time.After(500 * time.Millisecond):
				fmt.Println("[select] таймаут ожидания сообщения")
			}
		}
	}()

	<-done
	fmt.Println("Работа завершена.")
}