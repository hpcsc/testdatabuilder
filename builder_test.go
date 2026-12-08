//go:build unit

package testdatabuilder_test

import (
	"cmp"
	"math"
	"slices"
	"testing"
	"testing/synctest"
	"time"
	"unsafe"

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

type item struct {
	SKU      string
	Quantity int
}

type containers struct {
	Item         *item
	Count        *int
	Items        []item
	ItemPointers []*item
	Words        []string
	ItemsBySKU   map[string]item
	CountsByName map[string][]int
	Pair         [2]item
	Grid         [2][3]int
	Any          any
	Callback     func()
	Events       chan int
	Complex64    complex64
	Complex128   complex128
	Raw          unsafe.Pointer
}

type flags struct {
	NamesByFlag map[bool]string
}

type chain struct {
	Name string
	Next *chain
}

type tree struct {
	Name     string
	Children []tree
}

type graph struct {
	Name  string
	Links map[string]graph
}

type folder struct {
	Name       string
	Subfolders []*folder
}

type grid struct {
	Name string
	Rows [][2]grid
}

type person struct {
	Name     string
	Employer *company
}

type company struct {
	Name  string
	Owner *person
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

		t.Run("fills a pointer field with a pointer to a filled value", func(t *testing.T) {
			value := tdb.New[containers]().Build(t)

			require.NotEmpty(t, value.Item.SKU)
			requireBetween(t, value.Item.Quantity, 1, 1000)
			requireBetween(t, *value.Count, 1, 1000)
		})

		t.Run("fills slice and map fields with 1 to 5 filled elements", func(t *testing.T) {
			lengths := map[int]bool{}
			for _, value := range tdb.New[containers]().BuildMany(t, 200) {
				for _, length := range []int{len(value.Items), len(value.ItemPointers), len(value.Words),
					len(value.ItemsBySKU), len(value.CountsByName)} {
					requireBetween(t, length, 1, 5)
					lengths[length] = true
				}
				for _, element := range value.Items {
					require.NotEmpty(t, element.SKU)
				}
				for _, element := range value.ItemPointers {
					require.NotEmpty(t, element.SKU)
				}
				for _, word := range value.Words {
					require.NotEmpty(t, word)
				}
				for sku, element := range value.ItemsBySKU {
					require.NotEmpty(t, sku)
					require.NotEmpty(t, element.SKU)
				}
				for _, counts := range value.CountsByName {
					requireBetween(t, len(counts), 1, 5)
					requireBetween(t, counts[0], 1, 1000)
				}
			}

			require.Equal(t, map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true}, lengths)
		})

		t.Run("gives a map as many elements as its key type has values when that is fewer", func(t *testing.T) {
			twoElements := 0
			for _, value := range tdb.New[flags]().BuildMany(t, 1000) {
				requireBetween(t, len(value.NamesByFlag), 1, 2)
				if len(value.NamesByFlag) == 2 {
					twoElements++
				}
			}

			require.Greater(t, twoElements, 700)
		})

		t.Run("fills every element of an array field", func(t *testing.T) {
			value := tdb.New[containers]().Build(t)

			require.NotEmpty(t, value.Pair[0].SKU)
			require.NotEmpty(t, value.Pair[1].SKU)
			for _, row := range value.Grid {
				for _, cell := range row {
					requireBetween(t, cell, 1, 1000)
				}
			}
		})

		t.Run("leaves interface, func and channel fields nil", func(t *testing.T) {
			value := tdb.New[containers]().Build(t)

			require.Nil(t, value.Any)
			require.Nil(t, value.Callback)
			require.Nil(t, value.Events)
		})

		t.Run("leaves complex and unsafe pointer fields zero", func(t *testing.T) {
			value := tdb.New[containers]().Build(t)

			require.Zero(t, value.Complex64)
			require.Zero(t, value.Complex128)
			require.Nil(t, value.Raw)
		})

		t.Run("fills a struct that contains itself through a pointer 2 levels deep", func(t *testing.T) {
			value := tdb.New[chain]().Build(t)

			require.NotEmpty(t, value.Next.Name)
			require.Nil(t, value.Next.Next)
		})

		t.Run("fills a struct that contains itself through a slice 2 levels deep", func(t *testing.T) {
			value := tdb.New[tree]().Build(t)

			require.NotEmpty(t, value.Children)
			for _, child := range value.Children {
				require.NotEmpty(t, child.Name)
				require.Nil(t, child.Children)
			}
		})

		t.Run("fills a struct that contains itself through a map 2 levels deep", func(t *testing.T) {
			value := tdb.New[graph]().Build(t)

			require.NotEmpty(t, value.Links)
			for _, link := range value.Links {
				require.NotEmpty(t, link.Name)
				require.Nil(t, link.Links)
			}
		})

		t.Run("fills a struct that contains itself through a slice of pointers 2 levels deep", func(t *testing.T) {
			value := tdb.New[folder]().Build(t)

			require.NotEmpty(t, value.Subfolders)
			for _, subfolder := range value.Subfolders {
				require.NotEmpty(t, subfolder.Name)
				require.Nil(t, subfolder.Subfolders)
			}
		})

		t.Run("fills a struct that contains itself through a slice of arrays 2 levels deep", func(t *testing.T) {
			value := tdb.New[grid]().Build(t)

			require.NotEmpty(t, value.Rows)
			for _, row := range value.Rows {
				for _, cell := range row {
					require.NotEmpty(t, cell.Name)
					require.Nil(t, cell.Rows)
				}
			}
		})

		t.Run("fills a struct that contains itself through another struct 2 levels deep", func(t *testing.T) {
			value := tdb.New[person]().Build(t)

			require.NotEmpty(t, value.Employer.Owner.Name)
			require.NotEmpty(t, value.Employer.Owner.Employer.Name)
			require.Nil(t, value.Employer.Owner.Employer.Owner)
		})

		t.Run("fills a map, slice or pointer type that contains itself 2 levels deep", func(t *testing.T) {
			type nestedMap map[string]nestedMap
			type nestedList []nestedList
			type nestedPointer *nestedPointer
			type selfContainers struct {
				Map     nestedMap
				List    nestedList
				Pointer nestedPointer
			}

			value := tdb.New[selfContainers]().Build(t)

			require.NotEmpty(t, value.Map)
			for _, inner := range value.Map {
				require.NotEmpty(t, inner)
				for _, innermost := range inner {
					require.Nil(t, innermost)
				}
			}
			require.NotEmpty(t, value.List)
			for _, inner := range value.List {
				require.NotEmpty(t, inner)
				for _, innermost := range inner {
					require.Nil(t, innermost)
				}
			}
			require.NotNil(t, value.Pointer)
			require.NotNil(t, *value.Pointer)
			require.Nil(t, **value.Pointer)
		})

		t.Run("fills the exported fields of an unexported embedded struct, and leaves other unexported fields zero", func(t *testing.T) {
			type identity struct {
				ID string
			}
			type audit struct {
				By string
			}
			type account struct {
				identity
				*audit
				Name      string
				checkedAt time.Time
			}

			value := tdb.New[account]().Build(t)

			require.NotEmpty(t, value.ID)
			require.NotEmpty(t, value.Name)
			require.Nil(t, value.audit)
			require.True(t, value.checkedAt.IsZero())
		})

		t.Run("fills every field when two fields have the same pointer, slice or map type", func(t *testing.T) {
			type twins struct {
				FirstItem   *item
				SecondItem  *item
				FirstItems  []item
				SecondItems []item
				FirstMap    map[string]item
				SecondMap   map[string]item
			}

			value := tdb.New[twins]().Build(t)

			require.NotNil(t, value.SecondItem)
			require.NotEmpty(t, value.SecondItems)
			require.NotEmpty(t, value.SecondMap)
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
