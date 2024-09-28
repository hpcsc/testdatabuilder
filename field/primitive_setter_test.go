package field

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/stretchr/testify/require"
)

func TestPrimitiveSetter(t *testing.T) {
	for _, test := range []struct {
		valueType reflect.Type
		generator func() any
	}{
		{
			valueType: reflect.TypeOf(int64(0)),
			generator: func() any { return gofakeit.Int64() },
		},
		{
			valueType: reflect.TypeOf(""),
			generator: func() any { return gofakeit.LoremIpsumWord() },
		},
		{
			valueType: reflect.TypeOf(float64(0)),
			generator: func() any { return gofakeit.Float64() },
		},
		{
			valueType: reflect.TypeOf(time.Time{}),
			generator: func() any { return gofakeit.Date() },
		},
	} {
		t.Run(fmt.Sprintf("able to set value of type %s", test.valueType.String()), func(t *testing.T) {
			s := NewPrimitiveSetter(test.generator)

			value := reflect.New(test.valueType)
			initialValue := value.Elem().Interface()

			s.Set(value.Interface())

			require.NotEqual(t, initialValue, value.Elem().Interface())
		})
	}
}
