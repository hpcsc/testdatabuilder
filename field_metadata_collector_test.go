//go:build unit

package testdatabuilder

import (
	"github.com/stretchr/testify/require"
	"reflect"
	"testing"
	"time"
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

		c := newFieldMetadataCollector[input]()

		fields := c.collect()
		require.ElementsMatch(t, []fieldMetadata{
			{
				name:        "String",
				reflectType: reflect.TypeOf(""),
			},
			{
				name:        "Int",
				reflectType: reflect.TypeOf(0),
			},
			{
				name:        "DateTime",
				reflectType: reflect.TypeOf(time.Now()),
			},
			{
				name:        "Bool",
				reflectType: reflect.TypeOf(false),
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

		c := newFieldMetadataCollector[input]()

		fields := c.collect()
		require.ElementsMatch(t, []fieldMetadata{
			{
				name:        "Sub",
				reflectType: reflect.TypeOf(subField{}),
				subFields: []fieldMetadata{
					{
						name:        "String",
						reflectType: reflect.TypeOf(""),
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

		c := newFieldMetadataCollector[input]()

		fields := c.collect()
		require.ElementsMatch(t, []fieldMetadata{
			{
				name:        "SliceOfStruct",
				reflectType: reflect.TypeOf([]element{}),
				subFields: []fieldMetadata{
					{
						name:        "String",
						reflectType: reflect.TypeOf(""),
					},
					{
						name:        "Int",
						reflectType: reflect.TypeOf(0),
					},
				},
			},
			{
				name:        "SliceOfString",
				reflectType: reflect.TypeOf([]string{}),
				subFields: []fieldMetadata{
					{
						reflectType: reflect.TypeOf(""),
					},
				},
			},
		}, fields)
	})
}
