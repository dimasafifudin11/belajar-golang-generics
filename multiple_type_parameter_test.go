package belajar_golang_generics

import (
	"fmt"
	"testing"
)

func MulitpleParameter[T1 any, T2 any](param1 T1, param2 T2) {
	fmt.Println(param1)
	fmt.Println(param2)
}

func TestMulitpleParameter(t *testing.T) {
	MulitpleParameter[string, int]("Dimas", 100)
	MulitpleParameter[int, string](100, "Dimas")
}
