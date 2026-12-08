package testdatabuilder

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/hpcsc/testdatabuilder/internal/fill"
)

type Builder[T any] struct {
	changes []func(fill.Walker, *T) error
}

func New[T any]() *Builder[T] {
	return &Builder[T]{}
}

func (b *Builder[T]) Set[V any](path string, value V) *Builder[T] {
	checkedPath := b.checkPath(path)
	converted, err := checkedPath.convert(reflect.ValueOf(&value).Elem())
	if err != nil {
		panic(fmt.Sprintf("testdatabuilder: Set(%q) on %s: %v", path, reflect.TypeFor[T](), err))
	}
	stored := b.copyOf(converted)
	return b.with(func(walker fill.Walker, target *T) error {
		checkedPath.set(reflect.ValueOf(target).Elem(), b.copyOf(stored), walker)
		return nil
	})
}

func (b *Builder[T]) SetFunc[V any](path string, generate func(f *gofakeit.Faker) V) *Builder[T] {
	checkedPath := b.checkPath(path)
	if _, err := checkedPath.convert(reflect.New(reflect.TypeFor[V]()).Elem()); err != nil {
		panic(fmt.Sprintf("testdatabuilder: SetFunc(%q) on %s: %v", path, reflect.TypeFor[T](), err))
	}
	return b.with(func(walker fill.Walker, target *T) error {
		value := generate(walker.Faker)
		converted, err := checkedPath.convert(reflect.ValueOf(&value).Elem())
		if err != nil {
			return fmt.Errorf("testdatabuilder: SetFunc(%q) on %s: %w", path, reflect.TypeFor[T](), err)
		}
		checkedPath.set(reflect.ValueOf(target).Elem(), converted, walker)
		return nil
	})
}

func (b *Builder[T]) SetZero(path string) *Builder[T] {
	checkedPath := b.checkPath(path)
	return b.with(func(walker fill.Walker, target *T) error {
		checkedPath.set(reflect.ValueOf(target).Elem(), reflect.Zero(checkedPath.fieldType), walker)
		return nil
	})
}

func (b *Builder[T]) With(changes ...func(*T)) *Builder[T] {
	wrapped := make([]func(fill.Walker, *T) error, len(changes))
	for i, change := range changes {
		wrapped[i] = func(_ fill.Walker, target *T) error {
			change(target)
			return nil
		}
	}
	return b.with(wrapped...)
}

func (b *Builder[T]) Build(t testing.TB, changes ...func(*T)) T {
	t.Helper()
	var value T
	faker, err := testFakers.loadOrStart(t)
	if err != nil {
		t.Fatal(err)
		return value
	}
	walker := fill.Walker{Faker: faker, MinElements: 1, MaxElements: 5}
	walker.Fill(reflect.ValueOf(&value).Elem())
	for _, change := range b.changes {
		if err := change(walker, &value); err != nil {
			t.Fatal(err)
		}
	}
	for _, change := range changes {
		change(&value)
	}
	return value
}

func (b *Builder[T]) BuildMany(t testing.TB, n int, changes ...func(*T)) []T {
	t.Helper()
	values := make([]T, n)
	for i := range values {
		values[i] = b.Build(t, changes...)
	}
	return values
}

func (b *Builder[T]) with(changes ...func(fill.Walker, *T) error) *Builder[T] {
	return &Builder[T]{changes: append(slices.Clip(b.changes), changes...)}
}

func (b *Builder[T]) checkPath(path string) fieldPath {
	checked, err := newFieldPath(reflect.TypeFor[T](), path)
	if err != nil {
		panic(err.Error())
	}
	return checked
}

func (b *Builder[T]) copyOf(value reflect.Value) reflect.Value {
	return b.copyValue(value, map[any]reflect.Value{})
}

func (b *Builder[T]) copyValue(value reflect.Value, copies map[any]reflect.Value) reflect.Value {
	switch value.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map:
		if value.IsNil() {
			return value
		}
		key := b.copyKey(value)
		if copied, found := copies[key]; found {
			return copied
		}
		return b.copyReference(value, key, copies)
	case reflect.Array:
		target := reflect.New(value.Type()).Elem()
		for i := range value.Len() {
			target.Index(i).Set(b.copyValue(value.Index(i), copies))
		}
		return target
	case reflect.Struct:
		target := reflect.New(value.Type()).Elem()
		target.Set(value)
		b.copyFields(target, value, copies)
		return target
	case reflect.Interface:
		if value.IsNil() {
			return value
		}
		target := reflect.New(value.Type()).Elem()
		target.Set(b.copyValue(value.Elem(), copies))
		return target
	}
	return value
}

func (b *Builder[T]) copyKey(value reflect.Value) any {
	length := 0
	if value.Kind() == reflect.Slice {
		length = value.Len()
	}
	return struct {
		address   uintptr
		valueType reflect.Type
		length    int
	}{value.Pointer(), value.Type(), length}
}

func (b *Builder[T]) copyReference(value reflect.Value, key any, copies map[any]reflect.Value) reflect.Value {
	switch value.Kind() {
	case reflect.Pointer:
		target := reflect.New(value.Type().Elem())
		copies[key] = target
		target.Elem().Set(b.copyValue(value.Elem(), copies))
		return target
	case reflect.Slice:
		target := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
		copies[key] = target
		for i := range value.Len() {
			target.Index(i).Set(b.copyValue(value.Index(i), copies))
		}
		return target
	default:
		target := reflect.MakeMapWithSize(value.Type(), value.Len())
		copies[key] = target
		for mapKey, element := range value.Seq2() {
			target.SetMapIndex(b.copyValue(mapKey, copies), b.copyValue(element, copies))
		}
		return target
	}
}

func (b *Builder[T]) copyFields(target, value reflect.Value, copies map[any]reflect.Value) {
	for i := range value.NumField() {
		field := target.Field(i)
		switch {
		case field.CanSet():
			field.Set(b.copyValue(value.Field(i), copies))
		case value.Type().Field(i).Anonymous && field.Kind() == reflect.Struct:
			b.copyFields(field, value.Field(i), copies)
		}
	}
}

func Build[T any](t testing.TB, changes ...func(*T)) T {
	t.Helper()
	return New[T]().Build(t, changes...)
}
