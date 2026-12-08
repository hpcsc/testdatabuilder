package testdatabuilder

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/hpcsc/testdatabuilder/internal/fill"
)

type pathIndex struct {
	position int
	key      reflect.Value
}

type pathStep struct {
	field   reflect.StructField
	indexes []pathIndex
}

type fieldPath struct {
	steps     []pathStep
	fieldType reflect.Type
}

func newFieldPath(root reflect.Type, text string) (fieldPath, error) {
	steps, fieldType, err := fieldPath{}.resolve(root, text)
	if err != nil {
		return fieldPath{}, fmt.Errorf("testdatabuilder: path %q on %s: %w", text, root, err)
	}
	return fieldPath{steps: steps, fieldType: fieldType}, nil
}

func (p fieldPath) convert(value reflect.Value) (reflect.Value, error) {
	from := value.Type()
	switch {
	case from.AssignableTo(p.fieldType):
		return value, nil
	case p.isNumber(from) && p.isNumber(p.fieldType):
		return p.convertNumber(value)
	case from.Kind() == p.fieldType.Kind() && (from.Kind() == reflect.String || from.Kind() == reflect.Bool):
		return value.Convert(p.fieldType), nil
	}
	return reflect.Value{}, fmt.Errorf("the field is %s, but the value is %s", p.fieldType, from)
}

func (p fieldPath) set(root reflect.Value, value reflect.Value, walker fill.Walker) {
	p.setSteps(root, p.steps, value, walker)
}

func (p fieldPath) resolve(root reflect.Type, text string) ([]pathStep, reflect.Type, error) {
	if text == "" {
		return nil, nil, errors.New("the path is empty")
	}
	var steps []pathStep
	current, name := root, root.String()
	for part := range strings.SplitSeq(text, ".") {
		fieldName, brackets, _ := strings.Cut(part, "[")
		if fieldName == "" {
			return nil, nil, errors.New("the path has an empty field name")
		}
		field, err := p.resolveField(current, name, fieldName)
		if err != nil {
			return nil, nil, err
		}
		step := pathStep{field: field}
		current, name = field.Type, fieldName
		for brackets != "" {
			index, after, closed := strings.Cut(brackets, "]")
			switch {
			case !closed:
				return nil, nil, fmt.Errorf("%q has an index with no \"]\"", part)
			case index == "":
				return nil, nil, fmt.Errorf("%q has an empty index", part)
			case after != "" && !strings.HasPrefix(after, "["):
				return nil, nil, fmt.Errorf("%q has text after an index", part)
			}
			resolved, err := p.resolveIndex(current, name, index)
			if err != nil {
				return nil, nil, err
			}
			step.indexes = append(step.indexes, resolved)
			current = p.pointedType(current).Elem()
			brackets = strings.TrimPrefix(after, "[")
		}
		steps = append(steps, step)
	}
	return steps, current, nil
}

func (p fieldPath) resolveField(current reflect.Type, name, fieldName string) (reflect.StructField, error) {
	structType := p.pointedType(current)
	if structType.Kind() != reflect.Struct {
		return reflect.StructField{}, fmt.Errorf("%s is a %s, so it has no field %q", name, structType, fieldName)
	}
	field, found := structType.FieldByName(fieldName)
	if !found || !field.IsExported() {
		return reflect.StructField{}, fmt.Errorf("%s has no exported field %q. Fields: %s",
			structType, fieldName, p.exportedFields(structType))
	}
	outer := structType
	for _, position := range field.Index {
		embedded := outer.Field(position)
		if !embedded.IsExported() && embedded.Type.Kind() == reflect.Pointer {
			return reflect.StructField{}, fmt.Errorf("%q goes through %s, an unexported embedded pointer that Build cannot set",
				fieldName, embedded.Name)
		}
		outer = p.pointedType(embedded.Type)
	}
	return field, nil
}

func (p fieldPath) resolveIndex(current reflect.Type, name, index string) (pathIndex, error) {
	container := p.pointedType(current)
	switch container.Kind() {
	case reflect.Slice, reflect.Array:
		position, err := strconv.Atoi(index)
		if err != nil || position < 0 {
			return pathIndex{}, fmt.Errorf("index %q of %s is not a whole number of 0 or more", index, name)
		}
		if container.Kind() == reflect.Array && position >= container.Len() {
			return pathIndex{}, fmt.Errorf("index %d is outside %s, which has %d elements", position, name, container.Len())
		}
		return pathIndex{position: position}, nil
	case reflect.Map:
		if container.Key().Kind() != reflect.String {
			return pathIndex{}, fmt.Errorf("%s has keys of type %s. A path can use only string keys", name, container.Key())
		}
		return pathIndex{key: reflect.ValueOf(index).Convert(container.Key())}, nil
	}
	return pathIndex{}, fmt.Errorf("%s is a %s, so it has no index", name, container)
}

func (p fieldPath) pointedType(current reflect.Type) reflect.Type {
	for current.Kind() == reflect.Pointer {
		current = current.Elem()
	}
	return current
}

func (p fieldPath) exportedFields(structType reflect.Type) string {
	var names []string
	for _, field := range reflect.VisibleFields(structType) {
		if field.IsExported() {
			names = append(names, field.Name)
		}
	}
	return strings.Join(names, ", ")
}

func (p fieldPath) isNumber(t reflect.Type) bool {
	return t.Kind() >= reflect.Int && t.Kind() <= reflect.Float64
}

func (p fieldPath) convertNumber(value reflect.Value) (reflect.Value, error) {
	target := reflect.New(p.fieldType).Elem()
	var fits bool
	switch {
	case target.CanFloat():
		fits = p.fitFloat(target, value)
	case value.CanInt():
		fits = p.fitInt(target, value.Int())
	case value.CanUint():
		fits = p.fitUint(target, value.Uint())
	default:
		fits = p.fitWholeFloat(target, value.Float())
	}
	if !fits {
		return reflect.Value{}, fmt.Errorf("the value %v does not fit in %s", value, p.fieldType)
	}
	return target, nil
}

func (p fieldPath) fitFloat(target reflect.Value, value reflect.Value) bool {
	var number float64
	switch {
	case value.CanInt():
		number = float64(value.Int())
	case value.CanUint():
		number = float64(value.Uint())
	default:
		number = value.Float()
	}
	if target.OverflowFloat(number) {
		return false
	}
	target.SetFloat(number)
	return true
}

func (p fieldPath) fitInt(target reflect.Value, number int64) bool {
	if target.CanInt() {
		if target.OverflowInt(number) {
			return false
		}
		target.SetInt(number)
		return true
	}
	if number < 0 || target.OverflowUint(uint64(number)) {
		return false
	}
	target.SetUint(uint64(number))
	return true
}

func (p fieldPath) fitUint(target reflect.Value, number uint64) bool {
	if target.CanInt() {
		if number > math.MaxInt64 || target.OverflowInt(int64(number)) {
			return false
		}
		target.SetInt(int64(number))
		return true
	}
	if target.OverflowUint(number) {
		return false
	}
	target.SetUint(number)
	return true
}

func (p fieldPath) fitWholeFloat(target reflect.Value, number float64) bool {
	if number != math.Trunc(number) {
		return false
	}
	if target.CanInt() {
		if number < math.MinInt64 || number >= math.MaxInt64 || target.OverflowInt(int64(number)) {
			return false
		}
		target.SetInt(int64(number))
		return true
	}
	if number < 0 || number >= math.MaxUint64 || target.OverflowUint(uint64(number)) {
		return false
	}
	target.SetUint(uint64(number))
	return true
}

func (p fieldPath) setSteps(current reflect.Value, steps []pathStep, value reflect.Value, walker fill.Walker) {
	if len(steps) == 0 {
		current.Set(value)
		return
	}
	for _, position := range steps[0].field.Index {
		current = p.fillPointers(current, walker).Field(position)
	}
	p.setIndexes(current, steps[0].indexes, steps[1:], value, walker)
}

func (p fieldPath) setIndexes(current reflect.Value, indexes []pathIndex, rest []pathStep, value reflect.Value, walker fill.Walker) {
	if len(indexes) == 0 {
		p.setSteps(current, rest, value, walker)
		return
	}
	current = p.fillPointers(current, walker)
	index := indexes[0]
	switch current.Kind() {
	case reflect.Slice:
		for current.Len() <= index.position {
			element := reflect.New(current.Type().Elem()).Elem()
			walker.Fill(element)
			current.Set(reflect.Append(current, element))
		}
		p.setIndexes(current.Index(index.position), indexes[1:], rest, value, walker)
	case reflect.Array:
		p.setIndexes(current.Index(index.position), indexes[1:], rest, value, walker)
	case reflect.Map:
		if current.IsNil() {
			current.Set(reflect.MakeMap(current.Type()))
		}
		element := reflect.New(current.Type().Elem()).Elem()
		if existing := current.MapIndex(index.key); existing.IsValid() {
			element.Set(existing)
		} else {
			walker.Fill(element)
		}
		p.setIndexes(element, indexes[1:], rest, value, walker)
		current.SetMapIndex(index.key, element)
	}
}

func (p fieldPath) fillPointers(current reflect.Value, walker fill.Walker) reflect.Value {
	for current.Kind() == reflect.Pointer {
		if current.IsNil() {
			target := reflect.New(current.Type().Elem())
			walker.Fill(target.Elem())
			current.Set(target)
		}
		current = current.Elem()
	}
	return current
}
