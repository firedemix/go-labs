package main

import "fmt"


type Book struct {
	Title  string
	Author string
	Year   int
}


type Stringer interface {
	String() string
}


func (b Book) String() string {
	return fmt.Sprintf("«%s» — %s (%d г.)", b.Title, b.Author, b.Year)
}


var _ Stringer = Book{}