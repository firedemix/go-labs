package main

import (
	"fmt"
	"sync"
)


type Request struct {
	A, B  float64
	Op    string
	Reply chan float64
}

func calculator(requests <-chan Request, wg *sync.WaitGroup) {
	defer wg.Done()
	for req := range requests {
		var result float64
		switch req.Op {
		case "+":
			result = req.A + req.B
		case "-":
			result = req.A - req.B
		case "*":
			result = req.A * req.B
		case "/":
			if req.B == 0 {
				fmt.Println("Ошибка: деление на ноль")
				close(req.Reply)
				continue
			}
			result = req.A / req.B
		default:
			fmt.Println("Неизвестная операция:", req.Op)
			close(req.Reply)
			continue
		}
		req.Reply <- result
		close(req.Reply)
	}
}

func main() {
	fmt.Println("=== Задание 5: многопоточный калькулятор ===")

	requests := make(chan Request)

	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go calculator(requests, &wg)
	}
	type op struct {
		a, b float64
		op   string
	}
	ops := []op{
		{10, 5, "+"}, {10, 5, "-"}, {10, 5, "*"}, {10, 4, "/"},
		{7, 0, "/"}, {3, 3, "+"}, {9, 2, "-"}, {6, 7, "*"},
	}

	var clientWg sync.WaitGroup
	for _, o := range ops {
		clientWg.Add(1)
		go func(o op) {
			defer clientWg.Done()
			reply := make(chan float64)
			requests <- Request{A: o.a, B: o.b, Op: o.op, Reply: reply}
			res, ok := <-reply
			if ok {
				fmt.Printf("%.2f %s %.2f = %.2f\n", o.a, o.op, o.b, res)
			} else {
				fmt.Printf("%.2f %s %.2f = ошибка\n", o.a, o.op, o.b)
			}
		}(o)
	}

	clientWg.Wait()
	close(requests)
	wg.Wait()
	fmt.Println("Калькулятор завершил работу.")
}