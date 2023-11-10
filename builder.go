package testdatabuilder

import (
	"github.com/brianvoe/gofakeit/v6"
	"math/rand"
	"reflect"
	"time"
)

func New[T any]() *Builder[T] {
	collector := newFieldMetadataCollector[T]()
	return &Builder[T]{
		metadataCollector:    collector,
		fieldsMetadata:       collector.collect(),
		fieldValueGenerators: make(map[string]func() string, 0),
		minSliceElements:     1,
		maxSliceElements:     5,
	}
}

type Builder[T any] struct {
	fieldsMetadata       []fieldMetadata
	metadataCollector    *fieldMetadataCollector[T]
	fieldValueGenerators map[string]func() string
	eager                bool
	minSliceElements     int
	maxSliceElements     int
}

func (b *Builder[T]) Build() *T {
	output := new(T)
	outputValue := reflect.ValueOf(output).Elem()
	b.setStructFields(outputValue, b.fieldsMetadata)
	return output
}

func (b *Builder[T]) Eager() *Builder[T] {
	b.eager = true
	return b
}

func (b *Builder[T]) StringField(fieldName string, valueGenerator func() string) *Builder[T] {
	b.fieldValueGenerators[fieldName] = valueGenerator
	return b
}

func (b *Builder[T]) setStructFields(valueToBeSet reflect.Value, valueMetadata []fieldMetadata) {
	for _, m := range valueMetadata {
		outputFieldValue := valueToBeSet.FieldByName(m.name)
		b.setField(outputFieldValue, m)
	}
}

func (b *Builder[T]) setField(fieldValue reflect.Value, metadata fieldMetadata) {
	switch metadata.reflectType.Kind() {
	case reflect.String:
		//fieldValue.SetString(gofakeit.LoremIpsumWord())
		fieldValue.Set(reflect.ValueOf(gofakeit.LoremIpsumWord()))
	case reflect.Int:
		fieldValue.SetInt(gofakeit.Int64())
	case reflect.Struct:
		if metadata.reflectType.ConvertibleTo(reflect.TypeOf(time.Time{})) {
			fieldValue.Set(reflect.ValueOf(gofakeit.Date()))
		} else if b.eager {
			nested := reflect.New(metadata.reflectType).Elem()
			b.setStructFields(nested, metadata.subFields)
			fieldValue.Set(nested)
		}
	case reflect.Slice:
		elementTyp := metadata.reflectType.Elem()
		elements := reflect.MakeSlice(reflect.SliceOf(elementTyp), 0, 1)

		noOfElements := b.minSliceElements + rand.Intn(b.maxSliceElements-b.minSliceElements)
		if elementTyp.Kind() == reflect.Struct {
			if b.eager {
				for i := 0; i < noOfElements; i++ {
					element := reflect.New(elementTyp).Elem()
					b.setStructFields(element, metadata.subFields)
					elements = reflect.Append(elements, element)
				}
			}
		} else {
			element := reflect.New(elementTyp).Elem()
			b.setField(element, metadata.subFields[0])
			elements = reflect.Append(elements, element)
		}

		fieldValue.Set(elements)
	}
}

func (b *Builder[T]) newSliceElement(elementTyp reflect.Type, metadata fieldMetadata) reflect.Value {
	element := reflect.New(elementTyp).Elem()
	if elementTyp.Kind() == reflect.Struct {
		b.setStructFields(element, metadata.subFields)
	} else {
		b.setField(element, metadata.subFields[0])
	}
	return element
}
