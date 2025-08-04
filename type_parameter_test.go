package belajar_golang_generics

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Length[T any](param T) T {
	fmt.Println(param)
	return param
}

func TestSample(t *testing.T) {
	var length string = Length[string]("Dimas")
	assert.Equal(t, "Dimas", length)

	var lengthNumber int = Length[int](100)
	assert.Equal(t, 100, lengthNumber)
}
