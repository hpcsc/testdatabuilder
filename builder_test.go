//go:build unit

package testdatabuilder

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

type primitive struct {
	String   string
	Int      int
	DateTime time.Time
	Bool     bool
}

type nestedStruct struct {
	Nested primitive
}

type sliceOfPrimitive struct {
	Elements []string
}

type sliceOfStruct struct {
	Elements []primitive
}

func TestBuilder(t *testing.T) {
	t.Run("by default", func(t *testing.T) {
		t.Run("generate randomised data for primitive fields", func(t *testing.T) {
			o := New[primitive]().Build()

			require.NotEmpty(t, o.String)
			require.NotEqual(t, 0, o.Int)
			require.NotEqual(t, time.Time{}, o.DateTime)
		})

		t.Run("generate random slice of primitive elements", func(t *testing.T) {
			o := New[sliceOfPrimitive]().Build()

			require.NotEmpty(t, o.Elements)
			for _, e := range o.Elements {
				require.NotEmpty(t, e)
			}
		})

		t.Run("leave default value for nested struct", func(t *testing.T) {
			o := New[nestedStruct]().Build()

			require.Empty(t, o.Nested.String)
			require.Equal(t, 0, o.Nested.Int)
			require.Equal(t, time.Time{}, o.Nested.DateTime)
		})

		t.Run("leave slice of struct empty", func(t *testing.T) {
			o := New[sliceOfStruct]().Build()

			require.Empty(t, o.Elements)
		})
	})

	t.Run("eager", func(t *testing.T) {
		t.Run("generate random data for nested struct", func(t *testing.T) {
			o := New[nestedStruct]().Eager().Build()

			require.NotEmpty(t, o.Nested.String)
			require.NotEqual(t, 0, o.Nested.Int)
			require.NotEqual(t, time.Time{}, o.Nested.DateTime)
		})

		t.Run("generate random slice of struct elements", func(t *testing.T) {
			o := New[sliceOfStruct]().Eager().Build()

			require.NotEmpty(t, o.Elements)
			for _, e := range o.Elements {
				require.NotEmpty(t, e.String)
				require.NotEqual(t, 0, e.Int)
				require.NotEqual(t, time.Time{}, e.DateTime)
			}
		})
	})
}
