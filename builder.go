package testdatabuilder

import (
	"reflect"
	"slices"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/hpcsc/testdatabuilder/internal/fill"
)

type Builder[T any] struct {
	changes []func(*T)
}

func New[T any]() *Builder[T] {
	return &Builder[T]{}
}

func (b *Builder[T]) With(changes ...func(*T)) *Builder[T] {
	return &Builder[T]{changes: append(slices.Clip(b.changes), changes...)}
}

func (b *Builder[T]) Build(t testing.TB, changes ...func(*T)) T {
	var value T
	fill.Walker{Faker: gofakeit.New(0), MinElements: 1, MaxElements: 5}.Fill(reflect.ValueOf(&value).Elem())
	for _, change := range b.changes {
		change(&value)
	}
	for _, change := range changes {
		change(&value)
	}
	return value
}

func (b *Builder[T]) BuildMany(t testing.TB, n int, changes ...func(*T)) []T {
	values := make([]T, n)
	for i := range values {
		values[i] = b.Build(t, changes...)
	}
	return values
}

func Build[T any](t testing.TB, changes ...func(*T)) T {
	return New[T]().Build(t, changes...)
}
