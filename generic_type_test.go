package belajar_golang_generics

import (
	"fmt"
	"testing"
)

type Bag[T any] []T

// type Benda []string

func PrintBag[T any](bag Bag[T]) {
	for _, v := range bag {
		fmt.Println(v)
	}
}

func TestBagString(t *testing.T) {
	names := Bag[string]{"Muhammad", "Dimas", "Afifudin"}
	// names:= []string{"Muhammad", "Dimas", "Afifudin"}
	PrintBag(names)
}

func TestBagInt(t *testing.T) {
	numbers := Bag[int]{1, 2, 3, 4, 5}
	PrintBag(numbers)
}
