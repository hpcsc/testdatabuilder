//go:build unit

package testdatabuilder_test

import (
	"cmp"
	"math"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	tdb "github.com/hpcsc/testdatabuilder"
	"github.com/stretchr/testify/require"
)

type status string

type region struct {
	Name string
}

type address struct {
	Street string
	City   string
	Region region
}

type Audit struct {
	CreatedBy string
	UpdatedAt time.Time
}

type cents struct {
	amount int64
}

type user struct {
	Audit
	Name    string
	Status  status
	Age     int
	Address address
	Balance cents
	note    string
}

type scalars struct {
	String   string
	Named    status
	Int      int
	Int8     int8
	Int16    int16
	Int32    int32
	Int64    int64
	Uint     uint
	Uint8    uint8
	Uint16   uint16
	Uint32   uint32
	Uint64   uint64
	Uintptr  uintptr
	Float32  float32
	Float64  float64
	Bool     bool
	Time     time.Time
	Duration time.Duration
}

func TestBuilder(t *testing.T) {
	t.Run("build", func(t *testing.T) {
		t.Run("fills a string field, also of a named string type, with a word", func(t *testing.T) {
			value := tdb.New[scalars]().Build(t)

			require.NotEmpty(t, value.String)
			require.NotEmpty(t, value.Named)
		})

		t.Run("fills every integer field wider than 8 bits with values from 1 to 1000", func(t *testing.T) {
			var signed []int64
			var unsigned []uint64
			for _, value := range tdb.New[scalars]().BuildMany(t, 5000) {
				signed = append(signed, int64(value.Int), int64(value.Int16), int64(value.Int32), value.Int64)
				unsigned = append(unsigned, uint64(value.Uint), uint64(value.Uint16), uint64(value.Uint32),
					value.Uint64, uint64(value.Uintptr))
			}

			require.Equal(t, []int64{1, 1000}, []int64{slices.Min(signed), slices.Max(signed)})
			require.Equal(t, []uint64{1, 1000}, []uint64{slices.Min(unsigned), slices.Max(unsigned)})
		})

		t.Run("fills an 8-bit integer field with values from 1 to the maximum of its type", func(t *testing.T) {
			var signed []int8
			var unsigned []uint8
			for _, value := range tdb.New[scalars]().BuildMany(t, 5000) {
				signed = append(signed, value.Int8)
				unsigned = append(unsigned, value.Uint8)
			}

			require.Equal(t, []int8{1, math.MaxInt8}, []int8{slices.Min(signed), slices.Max(signed)})
			require.Equal(t, []uint8{1, math.MaxUint8}, []uint8{slices.Min(unsigned), slices.Max(unsigned)})
		})

		t.Run("fills a float field with values from 1 to 1000 with 2 decimal places", func(t *testing.T) {
			var floats []float64
			for _, value := range tdb.New[scalars]().BuildMany(t, 5000) {
				require.Equal(t, math.Round(value.Float64*100)/100, value.Float64)
				require.Equal(t, float32(math.Round(float64(value.Float32)*100)/100), value.Float32)
				floats = append(floats, value.Float64, float64(value.Float32))
			}

			requireBetween(t, slices.Min(floats), 1, 2)
			requireBetween(t, slices.Max(floats), 999, 1000)
			require.True(t, slices.ContainsFunc(floats, func(f float64) bool { return f != math.Trunc(f) }))
		})

		t.Run("fills a bool field with true in some values and false in others", func(t *testing.T) {
			trueCount := 0
			for _, value := range tdb.New[scalars]().BuildMany(t, 100) {
				if value.Bool {
					trueCount++
				}
			}

			require.Greater(t, trueCount, 0)
			require.Less(t, trueCount, 100)
		})

		t.Run("fills a time field with a UTC time in the last year, to the microsecond", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				now := time.Now()

				olderThanElevenAndAHalfMonths := 0
				for _, value := range tdb.New[scalars]().BuildMany(t, 1000) {
					require.False(t, value.Time.Before(now.AddDate(-1, 0, 0)))
					require.False(t, value.Time.After(now))
					require.Equal(t, time.UTC, value.Time.Location())
					require.Equal(t, value.Time.Truncate(time.Microsecond), value.Time)
					if value.Time.Before(now.AddDate(0, -11, -15)) {
						olderThanElevenAndAHalfMonths++
					}
				}
				require.Greater(t, olderThanElevenAndAHalfMonths, 0)
			})
		})

		t.Run("fills a duration field with a value from 1 second to 1 hour", func(t *testing.T) {
			for _, value := range tdb.New[scalars]().BuildMany(t, 100) {
				requireBetween(t, value.Duration, time.Second, time.Hour)
			}
		})

		t.Run("fills the exported fields of nested and embedded structs at all levels", func(t *testing.T) {
			value := tdb.New[user]().Build(t)

			require.NotEmpty(t, value.Address.Street)
			require.NotEmpty(t, value.Address.City)
			require.NotEmpty(t, value.Address.Region.Name)
			require.NotEmpty(t, value.CreatedBy)
			require.False(t, value.UpdatedAt.IsZero())
		})

		t.Run("leaves unexported fields and structs with no exported fields zero", func(t *testing.T) {
			value := tdb.New[user]().Build(t)

			require.Empty(t, value.note)
			require.Equal(t, cents{}, value.Balance)
		})

		t.Run("the Build function fills a value and applies the changes it gets", func(t *testing.T) {
			changed := tdb.Build(t, func(u *user) { u.Name = "Ada Lovelace" })
			plain := tdb.Build[user](t)

			require.Equal(t, "Ada Lovelace", changed.Name)
			require.NotEmpty(t, changed.Address.City)
			require.NotEmpty(t, plain.Name)
		})
	})

	t.Run("with", func(t *testing.T) {
		t.Run("runs its changes after the fill, in the order of the calls", func(t *testing.T) {
			value := tdb.New[user]().
				With(func(u *user) { u.Name = "Ada Lovelace" }).
				With(func(u *user) { u.Name = "Grace Hopper" }, func(u *user) { u.Age = 36 }).
				Build(t)

			require.Equal(t, "Grace Hopper", value.Name)
			require.Equal(t, 36, value.Age)
			require.NotEmpty(t, value.Address.City)
		})

		t.Run("runs the changes given to Build after the changes of the builder, in order", func(t *testing.T) {
			value := tdb.New[user]().
				With(func(u *user) { u.Name = "Ada Lovelace" }).
				Build(t,
					func(u *user) { u.Name = "Grace Hopper" },
					func(u *user) { u.Name = "Katherine Johnson" },
					func(u *user) { u.Age = 36 })

			require.Equal(t, "Katherine Johnson", value.Name)
			require.Equal(t, 36, value.Age)
		})

		t.Run("leaves the builder it was called on unchanged", func(t *testing.T) {
			original := tdb.New[user]()

			_ = original.With(func(u *user) { u.Name = "Ada Lovelace" })

			require.NotEqual(t, "Ada Lovelace", original.Build(t).Name)
		})

		t.Run("gives two builders made from one builder their own changes", func(t *testing.T) {
			shared := tdb.New[user]().
				With(func(u *user) { u.Age = 1 }).
				With(func(u *user) { u.Age = 2 }).
				With(func(u *user) { u.Age = 3 })

			ada := shared.With(func(u *user) { u.Name = "Ada Lovelace" })
			grace := shared.With(func(u *user) { u.Name = "Grace Hopper" })

			require.Equal(t, "Ada Lovelace", ada.Build(t).Name)
			require.Equal(t, "Grace Hopper", grace.Build(t).Name)
			require.Equal(t, 3, shared.Build(t).Age)
		})
	})

	t.Run("build many", func(t *testing.T) {
		t.Run("returns the given number of values, each filled on its own", func(t *testing.T) {
			values := tdb.New[user]().BuildMany(t, 20)

			names := map[string]bool{}
			for _, value := range values {
				names[value.Name] = true
			}
			require.Len(t, values, 20)
			require.Greater(t, len(names), 1)
		})

		t.Run("applies the same changes to every value", func(t *testing.T) {
			values := tdb.New[user]().
				With(func(u *user) { u.Status = "suspended" }).
				BuildMany(t, 3, func(u *user) { u.Name = "Ada Lovelace" })

			require.Len(t, values, 3)
			for _, value := range values {
				require.Equal(t, status("suspended"), value.Status)
				require.Equal(t, "Ada Lovelace", value.Name)
			}
		})

		t.Run("returns no values for a count of zero", func(t *testing.T) {
			require.Empty(t, tdb.New[user]().BuildMany(t, 0))
		})
	})
}

func requireBetween[N cmp.Ordered](t *testing.T, value, low, high N) {
	t.Helper()
	require.Truef(t, value >= low && value <= high, "%v is not from %v to %v", value, low, high)
}
