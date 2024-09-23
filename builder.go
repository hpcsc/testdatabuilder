package testdatabuilder

import (
	"github.com/brianvoe/gofakeit/v6"
	"github.com/hpcsc/testdatabuilder/field"

	"math/rand"
	"reflect"
	"time"
)

func New[T any]() *Builder[T] {
	collector := field.NewMetadataCollector[T]()
	return &Builder[T]{
		metadataCollector:    collector,
		fieldsMetadata:       collector.Collect(),
		fieldValueGenerators: make(map[string]func() string, 0),
		minSliceElements:     1,
		maxSliceElements:     5,
	}
}

type Builder[T any] struct {
	fieldsMetadata       []field.Metadata
	metadataCollector    *field.MetadataCollector[T]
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

func (b *Builder[T]) setStructFields(valueToBeSet reflect.Value, valueMetadata []field.Metadata) {
	for _, m := range valueMetadata {
		outputFieldValue := valueToBeSet.FieldByName(m.Name)
		b.setField(outputFieldValue, m)
	}
}

func (b *Builder[T]) setField(fieldValue reflect.Value, metadata field.Metadata) {
	switch metadata.ReflectType.Kind() {
	case reflect.String:
		// fieldValue.SetString(gofakeit.LoremIpsumWord())
		fieldValue.Set(reflect.ValueOf(gofakeit.LoremIpsumWord()))
	case reflect.Int:
		fieldValue.SetInt(gofakeit.Int64())
	case reflect.Struct:
		if metadata.ReflectType.ConvertibleTo(reflect.TypeOf(time.Time{})) {
			fieldValue.Set(reflect.ValueOf(gofakeit.Date()))
		} else if b.eager {
			nested := reflect.New(metadata.ReflectType).Elem()
			b.setStructFields(nested, metadata.SubFields)
			fieldValue.Set(nested)
		}
	case reflect.Slice:
		elementTyp := metadata.ReflectType.Elem()
		elements := reflect.MakeSlice(reflect.SliceOf(elementTyp), 0, 1)

		noOfElements := b.minSliceElements + rand.Intn(b.maxSliceElements-b.minSliceElements)
		if elementTyp.Kind() == reflect.Struct {
			if b.eager {
				for i := 0; i < noOfElements; i++ {
					element := reflect.New(elementTyp).Elem()
					b.setStructFields(element, metadata.SubFields)
					elements = reflect.Append(elements, element)
				}
			}
		} else {
			element := reflect.New(elementTyp).Elem()
			b.setField(element, metadata.SubFields[0])
			elements = reflect.Append(elements, element)
		}

		fieldValue.Set(elements)
	}
}

func (b *Builder[T]) newSliceElement(elementTyp reflect.Type, metadata field.Metadata) reflect.Value {
	element := reflect.New(elementTyp).Elem()
	if elementTyp.Kind() == reflect.Struct {
		b.setStructFields(element, metadata.SubFields)
	} else {
		b.setField(element, metadata.SubFields[0])
	}
	return element
}
