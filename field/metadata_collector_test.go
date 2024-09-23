//go:build unit

package field

import (
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFieldMetadataCollector_Collect(t *testing.T) {
	t.Run("return primitive field metadata for fields that can be set", func(t *testing.T) {
		type input struct {
			String   string
			Int      int
			DateTime time.Time
			Bool     bool

			unsettable string
		}

		c := NewMetadataCollector[input]()

		fields := c.Collect()
		require.ElementsMatch(t, []Metadata{
			{
				Name:        "String",
				ReflectType: reflect.TypeOf(""),
			},
			{
				Name:        "Int",
				ReflectType: reflect.TypeOf(0),
			},
			{
				Name:        "DateTime",
				ReflectType: reflect.TypeOf(time.Now()),
			},
			{
				Name:        "Bool",
				ReflectType: reflect.TypeOf(false),
			},
		}, fields)
	})

	t.Run("return nested struct field metadata", func(t *testing.T) {
		type subField struct {
			String string
		}

		type input struct {
			Sub subField
		}

		c := NewMetadataCollector[input]()

		fields := c.Collect()
		require.ElementsMatch(t, []Metadata{
			{
				Name:        "Sub",
				ReflectType: reflect.TypeOf(subField{}),
				SubFields: []Metadata{
					{
						Name:        "String",
						ReflectType: reflect.TypeOf(""),
					},
				},
			},
		}, fields)
	})

	t.Run("return slice and its element metadata", func(t *testing.T) {
		type element struct {
			String string
			Int    int
		}

		type input struct {
			SliceOfStruct []element
			SliceOfString []string
		}

		c := NewMetadataCollector[input]()

		fields := c.Collect()
		require.ElementsMatch(t, []Metadata{
			{
				Name:        "SliceOfStruct",
				ReflectType: reflect.TypeOf([]element{}),
				SubFields: []Metadata{
					{
						Name:        "String",
						ReflectType: reflect.TypeOf(""),
					},
					{
						Name:        "Int",
						ReflectType: reflect.TypeOf(0),
					},
				},
			},
			{
				Name:        "SliceOfString",
				ReflectType: reflect.TypeOf([]string{}),
				SubFields: []Metadata{
					{
						ReflectType: reflect.TypeOf(""),
					},
				},
			},
		}, fields)
	})
}
