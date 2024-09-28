package field

import (
	"reflect"
)

func NewPrimitiveSetter(generator func() any) *PrimitiveSetter {
	return &PrimitiveSetter{
		valueGenerator: generator,
	}
}

type PrimitiveSetter struct {
	valueGenerator func() any
}

func (s PrimitiveSetter) Set(input any) {
	value := reflect.ValueOf(input).Elem()
	value.Set(reflect.ValueOf(s.valueGenerator()))
}
