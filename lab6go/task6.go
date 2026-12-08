package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"sync"
)

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func worker(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for line := range jobs {
		results <- fmt.Sprintf("[worker %d] %q -> %q", id, line, reverse(line))
	}
}

func main() {
	fmt.Println("=== Задание 6: пул воркеров ===")

	fmt.Print("Введите количество воркеров: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	numWorkers, err := strconv.Atoi(scanner.Text())
	if err != nil || numWorkers <= 0 {
		fmt.Println("Некорректное число воркеров, используем 3")
		numWorkers = 3
	}

	const inputFile = "input.txt"
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		lines := "hello world\nGo concurrency\nworker pool example\nlab six\nthe end\n"
		if err := os.WriteFile(inputFile, []byte(lines), 0644); err != nil {
			fmt.Println("Ошибка создания файла:", err)
			return
		}
	}

	file, err := os.Open(inputFile)
	if err != nil {
		fmt.Println("Ошибка открытия файла:", err)
		return
	}
	defer file.Close()

	jobs := make(chan string, 100)
	results := make(chan string, 100)

	var wg sync.WaitGroup
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	
	sc := bufio.NewScanner(file)
	go func() {
		for sc.Scan() {
			jobs <- sc.Text()
		}
		close(jobs) 
	}()

	
	go func() {
		wg.Wait()
		close(results)
	}()

	
	out, err := os.Create("output.txt")
	if err != nil {
		fmt.Println("Ошибка создания output.txt:", err)
		return
	}
	defer out.Close()

	fmt.Println("\n--- Результаты ---")
	for res := range results {
		fmt.Println(res)
		fmt.Fprintln(out, res)
	}

	fmt.Println("\nРезультаты также записаны в output.txt")
}