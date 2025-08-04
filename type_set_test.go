package belajar_golang_generics

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type Age int

type Number interface {
	~int | int8 | int32 | int64 |
		float32 | float64
}

func Min[T Number](a, b T) T {
	if a < b {
		return a
	} else {
		return b
	}
}

func TestMin(t *testing.T) {
	assert.Equal(t, 100, Min[int](100, 200))
	assert.Equal(t, int32(100), Min[int32](int32(200), int32(100)))
	assert.Equal(t, float32(100), Min[float32](float32(200), float32(100)))
	assert.Equal(t, Age(100), Min[Age](Age(200), Age(100)))
}

func TestMinTypeInference(t *testing.T) {
	assert.Equal(t, 100, Min(100, 200))
	assert.Equal(t, int32(100), Min(int32(200), int32(100)))
	assert.Equal(t, float32(100), Min(float32(200), float32(100)))
	assert.Equal(t, Age(100), Min(Age(200), Age(100)))
}
