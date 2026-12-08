package main

import "fmt"

func main() {
	array := [5]int{1, 2, 3, 4, 5}
	slice := array[1:4]
	fmt.Println("Срез:", slice)

	slice = append(slice, 6, 7)
	fmt.Println("После добавления:", slice)

	idx := 2
	slice = append(slice[:idx], slice[idx+1:]...)
	fmt.Println("После удаления:", slice)
}