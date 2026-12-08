package fill

import (
	"math"
	"reflect"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

const maxLevels = 2

var (
	timeType     = reflect.TypeFor[time.Time]()
	durationType = reflect.TypeFor[time.Duration]()
)

type Walker struct {
	Faker       *gofakeit.Faker
	TypeRules   map[reflect.Type]func(*gofakeit.Faker) reflect.Value
	MinElements int
	MaxElements int
}

func (w Walker) Fill(value reflect.Value) {
	w.fill(value, map[reflect.Type]int{})
}

func (w Walker) FillDefault(value reflect.Value) {
	w.fillDefault(value, map[reflect.Type]int{})
}

func (w Walker) fill(value reflect.Value, levels map[reflect.Type]int) {
	if rule, found := w.TypeRules[value.Type()]; found {
		value.Set(rule(w.Faker))
		return
	}
	w.fillDefault(value, levels)
}

func (w Walker) fillDefault(value reflect.Value, levels map[reflect.Type]int) {
	switch value.Type() {
	case timeType:
		value.Set(reflect.ValueOf(w.timeInLastYear()))
		return
	case durationType:
		value.SetInt(w.int64Between(int64(time.Second), int64(time.Hour)))
		return
	}

	switch value.Kind() {
	case reflect.String:
		value.SetString(w.Faker.LoremIpsumWord())
	case reflect.Bool:
		value.SetBool(w.Faker.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		highest := min(1000, int64(math.MaxInt64)>>(64-value.Type().Bits()))
		value.SetInt(w.int64Between(1, highest))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		highest := min(1000, uint64(math.MaxUint64)>>(64-value.Type().Bits()))
		value.SetUint(uint64(w.Faker.IntRange(1, int(highest))))
	case reflect.Float32, reflect.Float64:
		value.SetFloat(math.Round(w.Faker.Float64Range(1, 1000)*100) / 100)
	case reflect.Struct:
		levels[value.Type()]++
		for i := range value.NumField() {
			field := value.Field(i)
			switch {
			case field.CanSet():
				w.fill(field, levels)
			case value.Type().Field(i).Anonymous && field.Kind() == reflect.Struct:
				w.fillEmbedded(field, levels)
			}
		}
		levels[value.Type()]--
	case reflect.Pointer:
		if w.reachesLevelLimit(value.Type(), levels) {
			return
		}
		levels[value.Type()]++
		target := reflect.New(value.Type().Elem())
		w.fill(target.Elem(), levels)
		value.Set(target)
		levels[value.Type()]--
	case reflect.Slice:
		if w.reachesLevelLimit(value.Type(), levels) {
			return
		}
		levels[value.Type()]++
		count := w.elementCount()
		elements := reflect.MakeSlice(value.Type(), count, count)
		for i := range count {
			w.fill(elements.Index(i), levels)
		}
		value.Set(elements)
		levels[value.Type()]--
	case reflect.Array:
		for i := range value.Len() {
			w.fill(value.Index(i), levels)
		}
	case reflect.Map:
		if w.reachesLevelLimit(value.Type(), levels) {
			return
		}
		levels[value.Type()]++
		w.fillMap(value, levels)
		levels[value.Type()]--
	}
}

func (w Walker) fillEmbedded(value reflect.Value, levels map[reflect.Type]int) {
	rule, found := w.TypeRules[value.Type()]
	if !found {
		w.fillDefault(value, levels)
		return
	}
	w.setExportedFields(value, rule(w.Faker))
}

func (w Walker) setExportedFields(value, ruled reflect.Value) {
	for i := range value.NumField() {
		field := value.Field(i)
		switch {
		case field.CanSet():
			field.Set(ruled.Field(i))
		case value.Type().Field(i).Anonymous && field.Kind() == reflect.Struct:
			w.setExportedFields(field, ruled.Field(i))
		}
	}
}

func (w Walker) fillMap(value reflect.Value, levels map[reflect.Type]int) {
	count := w.elementCount()
	elements := reflect.MakeMapWithSize(value.Type(), count)
	for tries := 0; elements.Len() < count && tries < 100*count; tries++ {
		key := reflect.New(value.Type().Key()).Elem()
		w.fill(key, levels)
		element := reflect.New(value.Type().Elem()).Elem()
		w.fill(element, levels)
		elements.SetMapIndex(key, element)
	}
	value.Set(elements)
}

func (w Walker) reachesLevelLimit(container reflect.Type, levels map[reflect.Type]int) bool {
	seen := map[reflect.Type]bool{}
	for target := container; !seen[target]; target = target.Elem() {
		if levels[target] >= maxLevels {
			return true
		}
		seen[target] = true
		switch target.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
		default:
			return false
		}
	}
	return false
}

func (w Walker) elementCount() int {
	return w.Faker.IntRange(w.MinElements, w.MaxElements)
}

func (w Walker) timeInLastYear() time.Time {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	earliest := today.AddDate(-1, 0, 1).UnixMicro()
	return time.UnixMicro(w.int64Between(earliest, today.UnixMicro())).UTC()
}

func (w Walker) int64Between(lowest, highest int64) int64 {
	return lowest + int64(w.Faker.Uint64()%uint64(highest-lowest+1))
}
