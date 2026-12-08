package main

import "fmt"

func main() {
	fmt.Println("=== Задание 1: структура Person и метод вывода ===")
	p := Person{Name: "Иван", Age: 25}
	p.PrintInfo()

	fmt.Println("\n=== Задание 2: метод Birthday ===")
	p.Birthday()
	p.PrintInfo()
	p.Birthday()
	p.PrintInfo()

	fmt.Println("\n=== Задание 3: структура Circle и площадь ===")
	c := Circle{Radius: 5}
	fmt.Printf("Площадь круга с радиусом %.1f = %.2f\n", c.Radius, c.Area())

	fmt.Println("\n=== Задание 4: интерфейс Shape для Rectangle и Circle ===")
	shapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 2},
	}
	for _, s := range shapes {
		fmt.Printf("Тип %T, площадь = %.2f\n", s, s.Area())
	}

	fmt.Println("\n=== Задание 5: вывод площади всех фигур из среза Shape ===")
	PrintAreas(shapes)

	fmt.Println("\n=== Задание 6: интерфейс Stringer для Book ===")
	book := Book{Title: "Мастер и Маргарита", Author: "М. Булгаков", Year: 1940}
	fmt.Println(book.String())

	var s Stringer = book
	fmt.Println("Через интерфейс Stringer:", s.String())
}