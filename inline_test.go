package belajar_golang_generics

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func FindMin[T interface{ int | int64 | float64 }](a, b T) T {
	if a < b {
		return a
	} else {
		return b
	}
}

func TestFindMin(t *testing.T) {
	assert.Equal(t, 100, FindMin(100, 100))
	assert.Equal(t, int64(100), FindMin(int64(200), int64(100)))
	assert.Equal(t, float64(100.0), FindMin[float64](float64(100.0), float64(200.0)))
}

func GetFirst[T []E, E any](slice T) E {
	return slice[0]
}

func TestGetFirst(t *testing.T) {
	names := []string{
		"Muhammad", "Dimas", "Afifudin",
	}

	first := GetFirst[[]string, string](names)
	assert.Equal(t, "Muhammad", first)
}

func TestNewMapAndSliceFunc(t *testing.T) {
	map1 := map[string]string{
		"name": "Dimas",
	}

	map2 := map[string]string{
		"name": "Dimas",
	}

	assert.True(t, maps.Equal(map1, map2))

	slice1 := []string{"Dimas"}
	slice2 := []string{"Dimas"}

	assert.True(t, slices.Equal(slice1, slice2))
}
