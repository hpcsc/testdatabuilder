package fill

import (
	"math"
	"reflect"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

var (
	timeType     = reflect.TypeFor[time.Time]()
	durationType = reflect.TypeFor[time.Duration]()
)

type Walker struct {
	Faker *gofakeit.Faker
}

func (w Walker) Fill(value reflect.Value) {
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
		for i := range value.NumField() {
			if field := value.Field(i); field.CanSet() {
				w.Fill(field)
			}
		}
	}
}

func (w Walker) timeInLastYear() time.Time {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	earliest := today.AddDate(-1, 0, 1).UnixMicro()
	return time.UnixMicro(w.int64Between(earliest, today.UnixMicro())).UTC()
}

func (w Walker) int64Between(lowest, highest int64) int64 {
	return lowest + int64(w.Faker.Uint64()%uint64(highest-lowest+1))
}
