package testdatabuilder

import (
	"reflect"
)

type fieldMetadata struct {
	name        string
	reflectType reflect.Type

	subFields []fieldMetadata
}

func newFieldMetadataCollector[T any]() *fieldMetadataCollector[T] {
	return &fieldMetadataCollector[T]{}
}

type fieldMetadataCollector[T any] struct{}

func (f *fieldMetadataCollector[T]) collect() []fieldMetadata {
	t := new(T)
	return f.fieldsForStruct(t)
}

func (f *fieldMetadataCollector[T]) fieldsForStruct(input any) []fieldMetadata {
	var fields []fieldMetadata
	typ, value := reflectTypeAndValue(input)

	for i := 0; i < value.NumField(); i++ {
		fieldTyp := typ.Field(i)
		fieldValue := value.Field(i)
		if fieldValue.CanSet() {
			m := fieldMetadata{
				name:        fieldTyp.Name,
				reflectType: fieldTyp.Type,
			}

			switch fieldTyp.Type.Kind() {
			case reflect.Struct:
				emptyField := reflect.New(fieldTyp.Type).Interface()
				m.subFields = f.fieldsForStruct(emptyField)
			case reflect.Slice:
				elementTyp := fieldTyp.Type.Elem()
				if elementTyp.Kind() == reflect.Struct {
					emptyField := reflect.New(elementTyp).Interface()
					m.subFields = f.fieldsForStruct(emptyField)
				} else {
					m.subFields = append(m.subFields, fieldMetadata{
						reflectType: elementTyp,
					})
				}
			}

			fields = append(fields, m)
		}
	}
	return fields
}

func reflectTypeAndValue(t any) (reflect.Type, *reflect.Value) {
	typ := reflect.TypeOf(t)
	value := reflect.ValueOf(t)

	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
		value = value.Elem()
	}

	return typ, &value
}
