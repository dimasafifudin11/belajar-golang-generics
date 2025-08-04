package belajar_golang_generics

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

type Data[T any] struct {
	First, Second T
}

func (d *Data[_]) SayHello(name string) string {
	return "Hello " + name
}

func (d *Data[T]) ChangeFirst(first T) T {
	d.First = first
	return d.First
}
func TestData(t *testing.T) {
	data := Data[string]{
		First:  "Dimas",
		Second: "Afifudin",
	}

	fmt.Println(data)
}

func TestGenericMethod(t *testing.T) {
	data := Data[string]{
		First:  "Dimas",
		Second: "Afifudin",
	}

	assert.Equal(t, "Risma", data.ChangeFirst("Risma"))
	assert.Equal(t, "Hello Dimas", data.SayHello("Dimas"))
}
