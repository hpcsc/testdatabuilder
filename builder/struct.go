package builder

import "reflect"

type StructBuilder[T any] struct {
}

func ForStruct[T any]() *StructBuilder[T] {
	return &StructBuilder[T]{}
}

func (s *StructBuilder[T]) Build() *T {

}

type Metadata struct {
	Name           string
	ReflectType    reflect.Type
	ValueGenerator func() any

	SubFields []Metadata
}

func NewMetadataCollector[T any]() *MetadataCollector[T] {
	return &MetadataCollector[T]{}
}

type MetadataCollector[T any] struct{}

func (f *MetadataCollector[T]) Collect() []Metadata {
	t := new(T)
	return f.fieldsForStruct(t)
}

func (f *MetadataCollector[T]) fieldsForStruct(input any) []Metadata {
	var fields []Metadata
	typ, value := reflectTypeAndValue(input)

	for i := 0; i < value.NumField(); i++ {
		fieldValue := value.Field(i)
		if !fieldValue.CanSet() {
			continue
		}

		fieldTyp := typ.Field(i)

		m := Metadata{
			Name:        fieldTyp.Name,
			ReflectType: fieldTyp.Type,
		}

		switch fieldTyp.Type.Kind() {
		case reflect.Struct:
			emptyField := reflect.New(fieldTyp.Type).Interface()
			m.SubFields = f.fieldsForStruct(emptyField)
		case reflect.Slice:
			elementTyp := fieldTyp.Type.Elem()
			if elementTyp.Kind() == reflect.Struct {
				emptyField := reflect.New(elementTyp).Interface()
				m.SubFields = f.fieldsForStruct(emptyField)
			} else {
				m.SubFields = append(m.SubFields, Metadata{
					ReflectType: elementTyp,
				})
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
