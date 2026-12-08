//go:build unit

package testdatabuilder_test

import (
	"cmp"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"unsafe"

	"github.com/brianvoe/gofakeit/v7"
	tdb "github.com/hpcsc/testdatabuilder"
	"github.com/stretchr/testify/require"
)

type status string

type flag bool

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
	Flag     flag
	Time     time.Time
	Duration time.Duration
}

type item struct {
	SKU      string
	Quantity int
}

type containers struct {
	Item           *item
	Deep           **item
	Count          *int
	Backlog        *[]item
	Items          []item
	ItemPointers   []*item
	Words          []string
	ItemsBySKU     map[string]item
	CountsByName   map[string][]int
	QuantitiesByID map[int]int
	Pair           [2]item
	Grid           [2][3]int
	Any            any
	Callback       func()
	Events         chan int
	Complex64      complex64
	Complex128     complex128
	Raw            unsafe.Pointer
	CheckedAt      time.Time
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

type employee struct {
	*Audit
	Name string
}

type secret struct {
	Code string
}

type locker struct {
	*secret
	Name string
}

type safe struct {
	locker
}

type badge struct {
	Number string
}

type visitor struct {
	badge
	Name string
}

type box struct {
	Items []item
}

type shelf struct {
	Boxes []box
}

type report struct {
	Totals scalars
}

var seedLine = regexp.MustCompile(`^testdatabuilder: seed (\d+)\. Run again with TESTDATABUILDER_SEED=(\d+)$`)

type testRecorder struct {
	testing.TB
	name       string
	failed     bool
	failure    string
	logs       []string
	attributes map[string]string
	cleanups   []func()
}

func newTestRecorder(t *testing.T) *testRecorder {
	return newTestRecorderWithName(t, t.Name())
}

func newTestRecorderWithName(t *testing.T, name string) *testRecorder {
	recorder := &testRecorder{TB: t, name: name, attributes: map[string]string{}}
	t.Cleanup(recorder.finish)
	return recorder
}

func (r *testRecorder) Name() string {
	return r.name
}

func (r *testRecorder) Fatal(args ...any) {
	r.failed = true
	r.failure = fmt.Sprint(args...)
}

func (r *testRecorder) Failed() bool {
	return r.failed
}

func (r *testRecorder) Logf(format string, args ...any) {
	r.logs = append(r.logs, fmt.Sprintf(format, args...))
}

func (r *testRecorder) Attr(key, value string) {
	r.attributes[key] = value
}

func (r *testRecorder) Cleanup(cleanup func()) {
	r.cleanups = append(r.cleanups, cleanup)
}

func (r *testRecorder) finish() {
	for i := len(r.cleanups) - 1; i >= 0; i-- {
		r.cleanups[i]()
	}
	r.cleanups = nil
}

func buildEveryWayThatUsesTheFaker(t testing.TB) []containers {
	builder := tdb.New[containers]().
		Set("Pair[0]", tdb.New[item]().Build(t)).
		SetFunc("Words[0]", func(f *gofakeit.Faker) string { return f.LoremIpsumWord() }).
		SetZero("Item").
		Set("Item.Quantity", 3).
		Set("Items[7].Quantity", 4).
		Set("ItemsBySKU[new].Quantity", 5).
		With(func(c *containers) { c.Grid[0][0] = 6 }).
		Use(tdb.New[item]().SetFunc("SKU", func(f *gofakeit.Faker) string { return "sku " + f.Word() })).
		UseFunc(func(f *gofakeit.Faker) *int { return new(f.IntRange(1, 9)) }).
		OneOf(10, 20, 30, 40)
	return append(builder.BuildMany(t, 2), tdb.Build[containers](t))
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

		t.Run("lets a panic in a change go through Build", func(t *testing.T) {
			require.PanicsWithValue(t, "boom", func() {
				tdb.New[user]().With(func(*user) { panic("boom") }).Build(t)
			})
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

	t.Run("set", func(t *testing.T) {
		t.Run("sets a field of the value and keeps the other fields filled", func(t *testing.T) {
			value := tdb.New[user]().Set("Name", "Ada Lovelace").Build(t)

			require.Equal(t, "Ada Lovelace", value.Name)
			require.NotEmpty(t, value.Address.City)
		})

		t.Run("sets a field of an embedded struct by its promoted name", func(t *testing.T) {
			value := tdb.New[user]().Set("CreatedBy", "Ada Lovelace").Build(t)

			require.Equal(t, "Ada Lovelace", value.CreatedBy)
		})

		t.Run("sets a field of an unexported embedded struct by its promoted name", func(t *testing.T) {
			value := tdb.New[visitor]().Set("Number", "42").Build(t)

			require.Equal(t, "42", value.Number)
		})

		t.Run("sets a field of a nested struct", func(t *testing.T) {
			value := tdb.New[user]().Set("Address.Region.Name", "New South Wales").Build(t)

			require.Equal(t, "New South Wales", value.Address.Region.Name)
			require.NotEmpty(t, value.Address.City)
		})

		t.Run("makes and fills a value for a nil pointer on the path, also below the 2-level limit", func(t *testing.T) {
			value := tdb.New[chain]().Set("Next.Next.Name", "third").Build(t)

			require.Equal(t, "third", value.Next.Next.Name)
			require.NotEmpty(t, value.Next.Next.Next.Name)
		})

		t.Run("makes and fills a value for a nil embedded pointer that a promoted field goes through", func(t *testing.T) {
			value := tdb.New[employee]().SetZero("Audit").Set("CreatedBy", "Ada Lovelace").Build(t)

			require.Equal(t, "Ada Lovelace", value.CreatedBy)
			require.False(t, value.UpdatedAt.IsZero())
		})

		t.Run("sets a field behind a pointer to a pointer", func(t *testing.T) {
			value := tdb.New[containers]().Set("Deep.SKU", "deep").Build(t)

			require.Equal(t, "deep", (*value.Deep).SKU)
		})

		t.Run("sets a field of an element behind a pointer to a slice", func(t *testing.T) {
			value := tdb.New[containers]().Set("Backlog[0].SKU", "next").Build(t)

			require.Equal(t, "next", (*value.Backlog)[0].SKU)
		})

		t.Run("sets a field of a slice element", func(t *testing.T) {
			value := tdb.New[containers]().Set("Items[0].SKU", "sku-1").Build(t)

			require.Equal(t, "sku-1", value.Items[0].SKU)
		})

		t.Run("adds filled elements to a slice that is too short and keeps the elements it had", func(t *testing.T) {
			value := tdb.New[containers]().
				With(func(c *containers) { c.Items = []item{{SKU: "first", Quantity: 7}} }).
				Set("Items[2].SKU", "third").
				Build(t)

			require.Len(t, value.Items, 3)
			require.Equal(t, item{SKU: "first", Quantity: 7}, value.Items[0])
			require.NotEmpty(t, value.Items[1].SKU)
			require.Equal(t, "third", value.Items[2].SKU)
			requireBetween(t, value.Items[2].Quantity, 1, 1000)
		})

		t.Run("sets a field of an array element", func(t *testing.T) {
			value := tdb.New[containers]().Set("Pair[1].SKU", "right").Build(t)

			require.Equal(t, "right", value.Pair[1].SKU)
			require.NotEmpty(t, value.Pair[0].SKU)
		})

		t.Run("sets an element after another index", func(t *testing.T) {
			value := tdb.New[containers]().
				Set("Grid[1][2]", 9000).
				Set("CountsByName[team][5]", 7).
				Build(t)

			require.Equal(t, 9000, value.Grid[1][2])
			require.Equal(t, 7, value.CountsByName["team"][5])
		})

		t.Run("adds a filled element for a missing map key and keeps the other fields of an element that was there", func(t *testing.T) {
			value := tdb.New[containers]().
				With(func(c *containers) { c.ItemsBySKU = map[string]item{"a": {SKU: "a", Quantity: 7}} }).
				Set("ItemsBySKU[a].SKU", "renamed").
				Set("ItemsBySKU[b].SKU", "b").
				Build(t)

			require.Len(t, value.ItemsBySKU, 2)
			require.Equal(t, item{SKU: "renamed", Quantity: 7}, value.ItemsBySKU["a"])
			require.Equal(t, "b", value.ItemsBySKU["b"].SKU)
			requireBetween(t, value.ItemsBySKU["b"].Quantity, 1, 1000)
		})

		t.Run("makes a map for a key in a nil map", func(t *testing.T) {
			value := tdb.New[containers]().SetZero("ItemsBySKU").Set("ItemsBySKU[a].SKU", "a").Build(t)

			require.Len(t, value.ItemsBySKU, 1)
			require.Equal(t, "a", value.ItemsBySKU["a"].SKU)
		})

		t.Run("converts a string to a field of a named string type", func(t *testing.T) {
			value := tdb.New[user]().Set("Status", "suspended").Build(t)

			require.Equal(t, status("suspended"), value.Status)
		})

		t.Run("converts a bool to a field of a named bool type", func(t *testing.T) {
			on := tdb.New[scalars]().Set("Flag", true).Build(t)
			off := tdb.New[scalars]().Set("Flag", false).Build(t)

			require.Equal(t, flag(true), on.Flag)
			require.Equal(t, flag(false), off.Flag)
		})

		t.Run("accepts a number at the limits of the field", func(t *testing.T) {
			lowest := tdb.New[scalars]().Set("Int64", float64(math.MinInt64)).Build(t)
			highest := tdb.New[scalars]().Set("Int64", uint64(math.MaxInt64)).Build(t)
			zero := tdb.New[scalars]().Set("Uint32", 0).Set("Uintptr", 0.0).Build(t)

			require.Equal(t, int64(math.MinInt64), lowest.Int64)
			require.Equal(t, int64(math.MaxInt64), highest.Int64)
			require.Equal(t, uint32(0), zero.Uint32)
			require.Equal(t, uintptr(0), zero.Uintptr)
		})

		t.Run("accepts a number for any number field when the value fits", func(t *testing.T) {
			value := tdb.New[scalars]().
				Set("Int8", 127).
				Set("Uint8", uint(200)).
				Set("Uint", 7).
				Set("Int64", uint(42)).
				Set("Int", 2.0).
				Set("Uint16", 3.0).
				Set("Float64", 3).
				Set("Float32", uint8(4)).
				Build(t)

			require.Equal(t, int8(127), value.Int8)
			require.Equal(t, uint8(200), value.Uint8)
			require.Equal(t, uint(7), value.Uint)
			require.Equal(t, int64(42), value.Int64)
			require.Equal(t, 2, value.Int)
			require.Equal(t, uint16(3), value.Uint16)
			require.Equal(t, 3.0, value.Float64)
			require.Equal(t, float32(4), value.Float32)
		})

		t.Run("gives a float32 field the nearest float32 to any number in its range", func(t *testing.T) {
			fromFloat := tdb.New[scalars]().Set("Float32", 9.99).Build(t)
			fromInt := tdb.New[scalars]().Set("Float32", 16777217).Build(t)
			fromUint := tdb.New[scalars]().Set("Float32", uint(16777217)).Build(t)

			require.Equal(t, float32(9.99), fromFloat.Float32)
			require.Equal(t, float32(16777216), fromInt.Float32)
			require.Equal(t, float32(16777216), fromUint.Float32)
		})

		t.Run("accepts a whole value, the values from BuildMany and a typed nil pointer", func(t *testing.T) {
			items := tdb.New[item]().BuildMany(t, 2)

			value := tdb.New[containers]().
				Set("Pair[0]", item{SKU: "left", Quantity: 1}).
				Set("Items", items).
				Set("Item", (*item)(nil)).
				Build(t)

			require.Equal(t, item{SKU: "left", Quantity: 1}, value.Pair[0])
			require.Equal(t, items, value.Items)
			require.Nil(t, value.Item)
		})

		t.Run("runs with the other changes in the order of the calls, before the changes given to Build", func(t *testing.T) {
			value := tdb.New[user]().
				Set("Name", "Ada Lovelace").
				With(func(u *user) { u.Name = "Grace Hopper" }).
				Set("Age", 40).
				With(func(u *user) { u.Age = 36 }).
				Set("Status", "active").
				Build(t, func(u *user) { u.Status = "suspended" })

			require.Equal(t, "Grace Hopper", value.Name)
			require.Equal(t, 36, value.Age)
			require.Equal(t, status("suspended"), value.Status)
		})

		t.Run("leaves the builder it was called on unchanged", func(t *testing.T) {
			original := tdb.New[user]()

			_ = original.Set("Name", "Ada Lovelace")

			require.NotEqual(t, "Ada Lovelace", original.Build(t).Name)
		})

		t.Run("gives each value its own copy, so a later path does not change the builder it came from", func(t *testing.T) {
			type references struct {
				Items    []item
				Item     *item
				ByName   map[string]item
				Pointers [2]*item
			}

			shared := tdb.New[references]().
				Set("Items", []item{{SKU: "a", Quantity: 1}}).
				Set("Item", &item{SKU: "a", Quantity: 1}).
				Set("ByName", map[string]item{"a": {SKU: "a", Quantity: 1}}).
				Set("Pointers", [2]*item{{SKU: "a", Quantity: 1}})

			_ = shared.
				Set("Items[0].Quantity", 2).
				Set("Item.Quantity", 2).
				Set("ByName[x].Quantity", 2).
				Set("Pointers[0].Quantity", 2).
				Build(t)

			value := shared.Build(t)
			require.Equal(t, []item{{SKU: "a", Quantity: 1}}, value.Items)
			require.Equal(t, &item{SKU: "a", Quantity: 1}, value.Item)
			require.Equal(t, map[string]item{"a": {SKU: "a", Quantity: 1}}, value.ByName)
			require.Equal(t, &item{SKU: "a", Quantity: 1}, value.Pointers[0])
		})

		t.Run("does not change the value that the test gave to Set", func(t *testing.T) {
			type references struct {
				Items []item
				Any   any
			}
			items := []item{{SKU: "a", Quantity: 1}}
			listed := []int{1}

			value := tdb.New[references]().Set("Items", items).Set[any]("Any", listed).Build(t)
			value.Items[0].Quantity = 2
			value.Any.([]int)[0] = 2

			require.Equal(t, []item{{SKU: "a", Quantity: 1}}, items)
			require.Equal(t, []int{1}, listed)
		})

		t.Run("sets an interface field to nil", func(t *testing.T) {
			type holder struct {
				Any any
			}

			value := tdb.New[holder]().
				With(func(h *holder) { h.Any = "filled" }).
				Set[any]("Any", nil).
				Build(t)

			require.Nil(t, value.Any)
		})

		t.Run("copies the keys of a map, so a later change to a key by the test does not reach the builder", func(t *testing.T) {
			type holder struct {
				Counts map[*item]int
			}
			key := &item{SKU: "a"}
			builder := tdb.New[holder]().Set("Counts", map[*item]int{key: 1})

			key.SKU = "changed"

			for copied, count := range builder.Build(t).Counts {
				require.Equal(t, item{SKU: "a"}, *copied)
				require.Equal(t, 1, count)
			}
		})

		t.Run("copies two slices that start at one address and have different lengths", func(t *testing.T) {
			type window struct {
				All  []int
				Head []int
			}
			type holder struct {
				Window window
			}
			numbers := []int{1, 2, 3}

			value := tdb.New[holder]().Set("Window", window{All: numbers, Head: numbers[:1]}).Build(t)

			require.Equal(t, window{All: []int{1, 2, 3}, Head: []int{1}}, value.Window)
		})

		t.Run("keeps its own copy of the value, so a later change by the test does not reach the builder", func(t *testing.T) {
			type references struct {
				Items []item
			}
			items := []item{{SKU: "a", Quantity: 1}}
			builder := tdb.New[references]().Set("Items", items)

			items[0].Quantity = 9

			require.Equal(t, []item{{SKU: "a", Quantity: 1}}, builder.Build(t).Items)
		})

		t.Run("copies the fields of an unexported embedded struct", func(t *testing.T) {
			type tags struct {
				Labels []string
			}
			type tagged struct {
				tags
				Name string
			}
			type holder struct {
				Tagged tagged
			}
			shared := tdb.New[holder]().Set("Tagged", tagged{tags: tags{Labels: []string{"a"}}})

			_ = shared.Set("Tagged.Labels[0]", "b").Build(t)

			require.Equal(t, []string{"a"}, shared.Build(t).Tagged.Labels)
		})

		t.Run("copies a pointer to a struct and a pointer to its first field as two pointers of their own types", func(t *testing.T) {
			type pair struct {
				Name string
				Size int
			}
			type both struct {
				Whole *pair
				First *string
			}
			type holder struct {
				Both both
			}
			original := &pair{Name: "a", Size: 1}

			value := tdb.New[holder]().Set("Both", both{Whole: original, First: &original.Name}).Build(t)

			require.Equal(t, &pair{Name: "a", Size: 1}, value.Both.Whole)
			require.Equal(t, "a", *value.Both.First)
		})

		t.Run("copies a map or a slice that contains itself", func(t *testing.T) {
			type links map[string]links
			type holder struct {
				Links links
				Items []any
			}
			graph := links{}
			graph["self"] = graph
			list := []any{nil}
			list[0] = list

			value := tdb.New[holder]().Set("Links", graph).Set("Items", list).Build(t)

			require.Equal(t, reflect.ValueOf(value.Links).Pointer(), reflect.ValueOf(value.Links["self"]).Pointer())
			require.NotEqual(t, reflect.ValueOf(graph).Pointer(), reflect.ValueOf(value.Links).Pointer())
			inner := value.Items[0].([]any)
			require.Same(t, &value.Items[0], &inner[0])
			require.NotSame(t, &list[0], &value.Items[0])
		})

		t.Run("copies a value that points to itself as a value that points to itself", func(t *testing.T) {
			type ring struct {
				Name string
				Next *ring
			}
			type holder struct {
				Ring *ring
			}
			original := &ring{Name: "first"}
			original.Next = original

			value := tdb.New[holder]().Set("Ring", original).Build(t)

			require.NotSame(t, original, value.Ring)
			require.Same(t, value.Ring, value.Ring.Next)
			require.Equal(t, "first", value.Ring.Name)
		})

		for _, scenario := range []struct {
			name    string
			call    func()
			message string
		}{
			{
				name:    "panics at the call for a field that does not exist, with the list of fields",
				call:    func() { tdb.New[user]().Set("Emial", "x") },
				message: `testdatabuilder: path "Emial" on testdatabuilder_test.user: testdatabuilder_test.user has no exported field "Emial". Fields: Audit, CreatedBy, UpdatedAt, Name, Status, Age, Address, Balance`,
			},
			{
				name:    "panics at the call for an unexported field",
				call:    func() { tdb.New[user]().Set("note", "x") },
				message: `testdatabuilder: path "note" on testdatabuilder_test.user: testdatabuilder_test.user has no exported field "note". Fields: Audit, CreatedBy, UpdatedAt, Name, Status, Age, Address, Balance`,
			},
			{
				name:    "panics at the call for a value of the wrong type",
				call:    func() { tdb.New[user]().Set("Age", "36") },
				message: `testdatabuilder: Set("Age") on testdatabuilder_test.user: the field is int, but the value is string`,
			},
			{
				name:    "panics at the call for a number that is too large for the field",
				call:    func() { tdb.New[scalars]().Set("Int8", 300) },
				message: `testdatabuilder: Set("Int8") on testdatabuilder_test.scalars: the value 300 does not fit in int8`,
			},
			{
				name:    "panics at the call for a negative number for an unsigned field",
				call:    func() { tdb.New[scalars]().Set("Uint", -1) },
				message: `testdatabuilder: Set("Uint") on testdatabuilder_test.scalars: the value -1 does not fit in uint`,
			},
			{
				name:    "panics at the call for an unsigned number above the maximum of a signed field",
				call:    func() { tdb.New[scalars]().Set("Int8", uint(200)) },
				message: `testdatabuilder: Set("Int8") on testdatabuilder_test.scalars: the value 200 does not fit in int8`,
			},
			{
				name:    "panics at the call for a number with a fraction for an integer field",
				call:    func() { tdb.New[scalars]().Set("Int", 2.5) },
				message: `testdatabuilder: Set("Int") on testdatabuilder_test.scalars: the value 2.5 does not fit in int`,
			},
			{
				name:    "panics at the call for a number for a string field",
				call:    func() { tdb.New[user]().Set("Name", 5) },
				message: `testdatabuilder: Set("Name") on testdatabuilder_test.user: the field is string, but the value is int`,
			},
			{
				name:    "panics at the call for a bool for a number field",
				call:    func() { tdb.New[user]().Set("Age", true) },
				message: `testdatabuilder: Set("Age") on testdatabuilder_test.user: the field is int, but the value is bool`,
			},
			{
				name:    "panics at the call for a struct of another type",
				call:    func() { tdb.New[user]().Set("Address", region{Name: "x"}) },
				message: `testdatabuilder: Set("Address") on testdatabuilder_test.user: the field is testdatabuilder_test.address, but the value is testdatabuilder_test.region`,
			},
			{
				name:    "panics at the call for a number too large for an unsigned field",
				call:    func() { tdb.New[scalars]().Set("Uint8", 256) },
				message: `testdatabuilder: Set("Uint8") on testdatabuilder_test.scalars: the value 256 does not fit in uint8`,
			},
			{
				name:    "panics at the call for an unsigned number above the maximum of int64",
				call:    func() { tdb.New[scalars]().Set("Int64", uint64(math.MaxInt64)+1) },
				message: `testdatabuilder: Set("Int64") on testdatabuilder_test.scalars: the value 9223372036854775808 does not fit in int64`,
			},
			{
				name:    "panics at the call for a float below the minimum of int64",
				call:    func() { tdb.New[scalars]().Set("Int64", -1e19) },
				message: `testdatabuilder: Set("Int64") on testdatabuilder_test.scalars: the value -1e+19 does not fit in int64`,
			},
			{
				name:    "panics at the call for a float one above the maximum of int64",
				call:    func() { tdb.New[scalars]().Set("Int64", 9223372036854775808.0) },
				message: `testdatabuilder: Set("Int64") on testdatabuilder_test.scalars: the value 9.223372036854776e+18 does not fit in int64`,
			},
			{
				name:    "panics at the call for a float one above the maximum of uint64",
				call:    func() { tdb.New[scalars]().Set("Uint64", 18446744073709551616.0) },
				message: `testdatabuilder: Set("Uint64") on testdatabuilder_test.scalars: the value 1.8446744073709552e+19 does not fit in uint64`,
			},
			{
				name:    "panics at the call for a float with a fraction for an unsigned field",
				call:    func() { tdb.New[scalars]().Set("Uint", 2.5) },
				message: `testdatabuilder: Set("Uint") on testdatabuilder_test.scalars: the value 2.5 does not fit in uint`,
			},
			{
				name:    "panics at the call for a float too large for an unsigned field",
				call:    func() { tdb.New[scalars]().Set("Uint8", 300.0) },
				message: `testdatabuilder: Set("Uint8") on testdatabuilder_test.scalars: the value 300 does not fit in uint8`,
			},
			{
				name:    "panics at the call for a negative float for an unsigned field",
				call:    func() { tdb.New[scalars]().Set("Uint8", -1.0) },
				message: `testdatabuilder: Set("Uint8") on testdatabuilder_test.scalars: the value -1 does not fit in uint8`,
			},
			{
				name:    "panics at the call for a float above the maximum of an integer field",
				call:    func() { tdb.New[scalars]().Set("Int16", 40000.0) },
				message: `testdatabuilder: Set("Int16") on testdatabuilder_test.scalars: the value 40000 does not fit in int16`,
			},
			{
				name:    "panics at the call for a float above the maximum of a float32 field",
				call:    func() { tdb.New[scalars]().Set("Float32", 1e39) },
				message: `testdatabuilder: Set("Float32") on testdatabuilder_test.scalars: the value 1e+39 does not fit in float32`,
			},
			{
				name:    "panics at the call for a field behind an unexported embedded pointer",
				call:    func() { tdb.New[locker]().Set("Code", "1234") },
				message: `testdatabuilder: path "Code" on testdatabuilder_test.locker: "Code" goes through secret, an unexported embedded pointer that Build cannot set`,
			},
			{
				name:    "panics at the call for a field behind an unexported embedded pointer two levels down",
				call:    func() { tdb.New[safe]().Set("Code", "1234") },
				message: `testdatabuilder: path "Code" on testdatabuilder_test.safe: "Code" goes through secret, an unexported embedded pointer that Build cannot set`,
			},
			{
				name:    "panics at the call for an unsigned number above the maximum of an unsigned field",
				call:    func() { tdb.New[scalars]().Set("Uint8", uint(256)) },
				message: `testdatabuilder: Set("Uint8") on testdatabuilder_test.scalars: the value 256 does not fit in uint8`,
			},
			{
				name:    "panics at the call for an index on a field that is not a slice, array or map",
				call:    func() { tdb.New[user]().Set("Name[0]", "x") },
				message: `testdatabuilder: path "Name[0]" on testdatabuilder_test.user: Name is a string, so it has no index`,
			},
			{
				name:    "panics at the call for an index outside an array, with the length of the array",
				call:    func() { tdb.New[containers]().Set("Pair[2].SKU", "x") },
				message: `testdatabuilder: path "Pair[2].SKU" on testdatabuilder_test.containers: index 2 is outside Pair, which has 2 elements`,
			},
			{
				name:    "panics at the call for a key of a map that does not have string keys",
				call:    func() { tdb.New[containers]().Set("QuantitiesByID[1]", 5) },
				message: `testdatabuilder: path "QuantitiesByID[1]" on testdatabuilder_test.containers: QuantitiesByID has keys of type int. A path can use only string keys`,
			},
			{
				name:    "panics at the call for a field name after a value that is not a struct",
				call:    func() { tdb.New[user]().Set("Name.First", "x") },
				message: `testdatabuilder: path "Name.First" on testdatabuilder_test.user: Name is a string, so it has no field "First"`,
			},
			{
				name:    "panics at the call for an empty path",
				call:    func() { tdb.New[user]().Set("", "x") },
				message: `testdatabuilder: path "" on testdatabuilder_test.user: the path is empty`,
			},
			{
				name:    "panics at the call for a path with an empty field name",
				call:    func() { tdb.New[user]().Set("Address..City", "x") },
				message: `testdatabuilder: path "Address..City" on testdatabuilder_test.user: the path has an empty field name`,
			},
			{
				name:    "panics at the call for an index with no closing bracket",
				call:    func() { tdb.New[containers]().Set("Items[0", "x") },
				message: `testdatabuilder: path "Items[0" on testdatabuilder_test.containers: "Items[0" has an index with no "]"`,
			},
			{
				name:    "panics at the call for an empty index",
				call:    func() { tdb.New[containers]().Set("Items[]", "x") },
				message: `testdatabuilder: path "Items[]" on testdatabuilder_test.containers: "Items[]" has an empty index`,
			},
			{
				name:    "panics at the call for text after an index",
				call:    func() { tdb.New[containers]().Set("Items[0]SKU", "x") },
				message: `testdatabuilder: path "Items[0]SKU" on testdatabuilder_test.containers: "Items[0]SKU" has text after an index`,
			},
			{
				name:    "panics at the call for a negative index",
				call:    func() { tdb.New[containers]().Set("Items[-1].SKU", "x") },
				message: `testdatabuilder: path "Items[-1].SKU" on testdatabuilder_test.containers: index "-1" of Items is not a whole number of 0 or more`,
			},
			{
				name:    "panics at the call for an index that is not a number",
				call:    func() { tdb.New[containers]().Set("Items[first].SKU", "x") },
				message: `testdatabuilder: path "Items[first].SKU" on testdatabuilder_test.containers: index "first" of Items is not a whole number of 0 or more`,
			},
		} {
			t.Run(scenario.name, func(t *testing.T) {
				require.PanicsWithValue(t, scenario.message, scenario.call)
			})
		}
	})

	t.Run("set func", func(t *testing.T) {
		t.Run("sets the field to a value from the function, which gets a faker", func(t *testing.T) {
			values := tdb.New[user]().
				SetFunc("Name", func(f *gofakeit.Faker) string { return "user " + f.LoremIpsumWord() }).
				BuildMany(t, 20)

			names := map[string]bool{}
			for _, value := range values {
				require.True(t, strings.HasPrefix(value.Name, "user "))
				names[value.Name] = true
			}
			require.Greater(t, len(names), 1)
		})

		t.Run("converts the value from the function as Set does", func(t *testing.T) {
			value := tdb.New[scalars]().SetFunc("Int8", func(*gofakeit.Faker) int { return 100 }).Build(t)

			require.Equal(t, int8(100), value.Int8)
		})

		t.Run("panics at the call when the field cannot take the type that the function returns", func(t *testing.T) {
			require.PanicsWithValue(t,
				`testdatabuilder: SetFunc("Age") on testdatabuilder_test.user: the field is int, but the value is string`,
				func() { tdb.New[user]().SetFunc("Age", func(*gofakeit.Faker) string { return "36" }) })
		})

		t.Run("panics at the call for a path that does not name a field", func(t *testing.T) {
			require.PanicsWithValue(t,
				`testdatabuilder: path "Address.Town" on testdatabuilder_test.user: testdatabuilder_test.address has no exported field "Town". Fields: Street, City, Region`,
				func() { tdb.New[user]().SetFunc("Address.Town", func(*gofakeit.Faker) string { return "x" }) })
		})

		t.Run("fails the test at Build when a number from the function does not fit", func(t *testing.T) {
			recorder := newTestRecorder(t)

			tdb.New[scalars]().SetFunc("Int8", func(*gofakeit.Faker) int { return 300 }).Build(recorder)

			require.Equal(t,
				`testdatabuilder: SetFunc("Int8") on testdatabuilder_test.scalars: the value 300 does not fit in int8`,
				recorder.failure)
		})
	})

	t.Run("set zero", func(t *testing.T) {
		t.Run("sets a pointer, slice or map field to nil", func(t *testing.T) {
			value := tdb.New[containers]().SetZero("Item").SetZero("Items").SetZero("ItemsBySKU").Build(t)

			require.Nil(t, value.Item)
			require.Nil(t, value.Items)
			require.Nil(t, value.ItemsBySKU)
		})

		t.Run("sets a string, number, bool or struct field to its zero value", func(t *testing.T) {
			value := tdb.New[user]().SetZero("Name").SetZero("Age").SetZero("Address").Build(t)
			flagged := tdb.New[scalars]().Set("Bool", true).SetZero("Bool").Build(t)

			require.Empty(t, value.Name)
			require.Zero(t, value.Age)
			require.Equal(t, address{}, value.Address)
			require.False(t, flagged.Bool)
		})

		t.Run("panics at the call for a path that does not name a field", func(t *testing.T) {
			require.PanicsWithValue(t,
				`testdatabuilder: path "Emial" on testdatabuilder_test.user: testdatabuilder_test.user has no exported field "Emial". Fields: Audit, CreatedBy, UpdatedAt, Name, Status, Age, Address, Balance`,
				func() { tdb.New[user]().SetZero("Emial") })
		})
	})

	t.Run("seed", func(t *testing.T) {
		t.Run("logs the seed one time and records it as an attribute when a test first builds a value", func(t *testing.T) {
			t.Setenv("TESTDATABUILDER_SEED", "")
			recorder := newTestRecorder(t)

			_ = tdb.New[user]().Build(recorder)
			_ = tdb.New[user]().BuildMany(recorder, 3)

			require.Len(t, recorder.logs, 1)
			match := seedLine.FindStringSubmatch(recorder.logs[0])
			require.NotNil(t, match, recorder.logs[0])
			require.Equal(t, match[1], match[2])
			require.Equal(t, map[string]string{"testdatabuilder.seed": match[1]}, recorder.attributes)
		})

		t.Run("logs the seed also when a cleanup that the test added before the first Build fails the test", func(t *testing.T) {
			recorder := newTestRecorder(t)
			recorder.Cleanup(func() { recorder.failed = true })

			_ = tdb.New[user]().Build(recorder)
			recorder.finish()

			require.True(t, recorder.failed)
			require.Len(t, recorder.logs, 1)
			require.Regexp(t, seedLine, recorder.logs[0])
		})

		t.Run("builds other values for one test name with another seed, and the same values again with the first seed", func(t *testing.T) {
			buildWithSeed := func(seed string) user {
				t.Setenv("TESTDATABUILDER_SEED", seed)
				var value user
				synctest.Test(t, func(t *testing.T) {
					value = tdb.Build[user](newTestRecorderWithName(t, "TestCheckout"))
				})
				return value
			}

			first, second, again := buildWithSeed("1"), buildWithSeed("2"), buildWithSeed("1")

			require.NotEqual(t, first, second)
			require.Equal(t, first, again)
		})

		t.Run("builds the same values again with the seed that a failed test logged, later on the same day", func(t *testing.T) {
			t.Setenv("TESTDATABUILDER_SEED", "")
			var failedRun []containers
			var loggedSeed string
			synctest.Test(t, func(t *testing.T) {
				recorder := newTestRecorderWithName(t, "TestCheckout")
				failedRun = buildEveryWayThatUsesTheFaker(recorder)
				recorder.failed = true
				recorder.finish()
				loggedSeed = seedLine.FindStringSubmatch(recorder.logs[0])[1]
			})

			t.Setenv("TESTDATABUILDER_SEED", loggedSeed)
			synctest.Test(t, func(t *testing.T) {
				time.Sleep(23 * time.Hour)

				require.Equal(t, failedRun, buildEveryWayThatUsesTheFaker(newTestRecorderWithName(t, "TestCheckout")))
			})
		})

		t.Run("builds the same values for a test and its subtest again with the one seed that the failed run logged", func(t *testing.T) {
			t.Setenv("TESTDATABUILDER_SEED", "")
			var failedParent, failedSubtest user
			var parentLogs, subtestLogs []string
			synctest.Test(t, func(t *testing.T) {
				parent := newTestRecorderWithName(t, "TestCheckout")
				subtest := newTestRecorderWithName(t, "TestCheckout/suspended_customer")
				failedParent, failedSubtest = tdb.Build[user](parent), tdb.Build[user](subtest)
				parent.failed, subtest.failed = true, true
				subtest.finish()
				parent.finish()
				parentLogs, subtestLogs = parent.logs, subtest.logs
			})
			require.Equal(t, parentLogs, subtestLogs)

			t.Setenv("TESTDATABUILDER_SEED", seedLine.FindStringSubmatch(parentLogs[0])[1])
			synctest.Test(t, func(t *testing.T) {
				parent := newTestRecorderWithName(t, "TestCheckout")
				subtest := newTestRecorderWithName(t, "TestCheckout/suspended_customer")

				require.Equal(t, failedParent, tdb.Build[user](parent))
				require.Equal(t, failedSubtest, tdb.Build[user](subtest))
			})
		})

		t.Run("uses the seed from TESTDATABUILDER_SEED, so a test with the same name builds the same values", func(t *testing.T) {
			t.Setenv("TESTDATABUILDER_SEED", "18446744073709551615")
			synctest.Test(t, func(t *testing.T) {
				first := newTestRecorderWithName(t, "TestCheckout")
				second := newTestRecorderWithName(t, "TestCheckout")

				require.Equal(t, tdb.New[user]().Build(first), tdb.New[user]().Build(second))

				first.failed = true
				first.finish()
				require.Equal(t, []string{"testdatabuilder: seed 18446744073709551615. Run again with TESTDATABUILDER_SEED=18446744073709551615"}, first.logs)
			})
		})

		t.Run("continues one sequence of values for every Build in a test", func(t *testing.T) {
			t.Setenv("TESTDATABUILDER_SEED", "8734512")
			synctest.Test(t, func(t *testing.T) {
				recorder := newTestRecorder(t)

				require.NotEqual(t, tdb.New[user]().Build(recorder), tdb.New[user]().Build(recorder))
			})
		})

		t.Run("gives each test its own values from the one seed of the run", func(t *testing.T) {
			t.Setenv("TESTDATABUILDER_SEED", "")
			first := newTestRecorderWithName(t, "TestCheckout")
			second := newTestRecorderWithName(t, "TestRefund")

			require.NotEqual(t, tdb.New[user]().Build(first), tdb.New[user]().Build(second))

			first.failed, second.failed = true, true
			first.finish()
			second.finish()
			require.Equal(t, first.logs, second.logs)
		})

		for _, text := range []string{"abc", "0", "-1", "18446744073709551616"} {
			t.Run(fmt.Sprintf("fails the test when TESTDATABUILDER_SEED is %q", text), func(t *testing.T) {
				t.Setenv("TESTDATABUILDER_SEED", text)
				recorder := newTestRecorder(t)

				_ = tdb.New[user]().Build(recorder)

				require.Equal(t,
					fmt.Sprintf(`testdatabuilder: TESTDATABUILDER_SEED must be a whole number from 1 to 18446744073709551615, not %q`, text),
					recorder.failure)
			})
		}

		t.Run("builds values from one shared builder in parallel tests", func(t *testing.T) {
			shared := tdb.New[user]().Set("Name", "Ada Lovelace")

			for i := range 8 {
				t.Run(fmt.Sprintf("parallel test %d", i), func(t *testing.T) {
					t.Parallel()
					for _, value := range shared.BuildMany(t, 10) {
						require.Equal(t, "Ada Lovelace", value.Name)
					}
				})
			}
		})
	})

	t.Run("use", func(t *testing.T) {
		t.Run("fills every value of the type of the other builder with the changes of that builder", func(t *testing.T) {
			addresses := tdb.New[address]().Set("City", "Sydney")

			value := tdb.New[user]().Use(addresses).Build(t)

			require.Equal(t, "Sydney", value.Address.City)
			require.NotEmpty(t, value.Address.Street)
		})

		t.Run("reaches values behind a pointer and in a slice, an array and a map", func(t *testing.T) {
			value := tdb.New[containers]().Use(tdb.New[item]().Set("SKU", "ruled")).Build(t)

			require.Equal(t, "ruled", value.Item.SKU)
			require.Equal(t, "ruled", (*value.Deep).SKU)
			require.Equal(t, "ruled", value.Pair[1].SKU)
			for _, element := range append(value.Items, *value.Backlog...) {
				require.Equal(t, "ruled", element.SKU)
			}
			for _, element := range value.ItemPointers {
				require.Equal(t, "ruled", element.SKU)
			}
			for _, element := range value.ItemsBySKU {
				require.Equal(t, "ruled", element.SKU)
			}
		})

		t.Run("reaches the values that Build makes for a field path", func(t *testing.T) {
			value := tdb.New[containers]().
				Use(tdb.New[item]().Set("SKU", "ruled")).
				SetZero("Item").
				Set("Item.Quantity", 3).
				SetZero("Items").
				Set("Items[2].Quantity", 4).
				Build(t)

			require.Equal(t, item{SKU: "ruled", Quantity: 3}, *value.Item)
			require.Equal(t, "ruled", value.Items[0].SKU)
			require.Equal(t, item{SKU: "ruled", Quantity: 4}, value.Items[2])
		})

		t.Run("keeps the type rules and element count of the other builder", func(t *testing.T) {
			boxes := tdb.New[box]().ElementCount(3, 3).Use(tdb.New[item]().Set("SKU", "boxed"))

			value := tdb.New[shelf]().ElementCount(1, 1).Use(boxes).Build(t)

			require.Len(t, value.Boxes, 1)
			require.Len(t, value.Boxes[0].Items, 3)
			require.Equal(t, "boxed", value.Boxes[0].Items[0].SKU)
		})

		t.Run("does not replace the value that Build returns", func(t *testing.T) {
			value := tdb.New[chain]().Use(tdb.New[chain]().Set("Name", "inner")).Build(t)

			require.NotEqual(t, "inner", value.Name)
			require.Equal(t, "inner", value.Next.Name)
		})

		t.Run("fails the test when the other builder fails", func(t *testing.T) {
			recorder := newTestRecorder(t)
			totals := tdb.New[scalars]().SetFunc("Int8", func(*gofakeit.Faker) int { return 300 })

			_ = tdb.New[report]().Use(totals).Build(recorder)

			require.Equal(t,
				`testdatabuilder: SetFunc("Int8") on testdatabuilder_test.scalars: the value 300 does not fit in int8`,
				recorder.failure)
		})

		t.Run("applies a type rule added after a Set to the fill, and the Set still wins", func(t *testing.T) {
			value := tdb.New[user]().
				Set("Address.City", "Set city").
				Use(tdb.New[address]().Set("Street", "Rule street")).
				Build(t)

			require.Equal(t, "Set city", value.Address.City)
			require.Equal(t, "Rule street", value.Address.Street)
		})

		t.Run("lets a later type rule for the same type win, whichever method made each", func(t *testing.T) {
			useThenFunc := tdb.New[user]().
				Use(tdb.New[address]().Set("City", "use")).
				UseFunc(func(*gofakeit.Faker) address { return address{City: "use func"} })
			funcThenOneOf := tdb.New[user]().
				UseFunc(func(*gofakeit.Faker) address { return address{City: "use func"} }).
				OneOf(address{City: "one of"})
			oneOfThenUse := tdb.New[user]().
				OneOf(address{City: "one of"}).
				Use(tdb.New[address]().Set("City", "use"))

			require.Equal(t, "use func", useThenFunc.Build(t).Address.City)
			require.Equal(t, "one of", funcThenOneOf.Build(t).Address.City)
			require.Equal(t, "use", oneOfThenUse.Build(t).Address.City)
		})

		t.Run("leaves the builder it was called on unchanged, also for the other type rules and the element count", func(t *testing.T) {
			original := tdb.New[containers]()

			_ = original.Use(tdb.New[item]().Set("SKU", "ruled"))
			_ = original.UseFunc(func(*gofakeit.Faker) string { return "use func" })
			_ = original.OneOf(7000)
			_ = original.ElementCount(0, 0)

			value := original.Build(t)
			require.NotEmpty(t, value.Items)
			require.NotEqual(t, "ruled", value.Items[0].SKU)
			require.NotEqual(t, "use func", value.Words[0])
			require.NotEqual(t, 7000, value.Items[0].Quantity)
		})
	})

	t.Run("use func", func(t *testing.T) {
		t.Run("fills every value of the type, also of a struct with only unexported fields, from the function", func(t *testing.T) {
			value := tdb.New[user]().UseFunc(func(*gofakeit.Faker) cents { return cents{amount: 4200} }).Build(t)

			require.Equal(t, cents{amount: 4200}, value.Balance)
		})

		t.Run("fills values of the kinds whose default is nil", func(t *testing.T) {
			value := tdb.New[containers]().
				UseFunc(func(*gofakeit.Faker) any { return "anything" }).
				UseFunc(func(*gofakeit.Faker) chan int { return make(chan int) }).
				Build(t)

			require.Equal(t, "anything", value.Any)
			require.NotNil(t, value.Events)
		})

		t.Run("replaces the rule of a shared builder in a test and leaves the shared builder unchanged", func(t *testing.T) {
			shared := tdb.New[user]().UseFunc(func(*gofakeit.Faker) address { return address{City: "shared"} })

			changed := shared.UseFunc(func(*gofakeit.Faker) address { return address{City: "test"} })

			require.Equal(t, "test", changed.Build(t).Address.City)
			require.Equal(t, "shared", shared.Build(t).Address.City)
		})
	})

	t.Run("one of", func(t *testing.T) {
		t.Run("gives two builders made from one builder their own type rules", func(t *testing.T) {
			shared := tdb.New[user]().UseFunc(func(*gofakeit.Faker) address { return address{City: "shared"} })

			first := shared.OneOf(status("first rule"))
			second := shared.OneOf(status("second rule"))

			require.Equal(t, status("first rule"), first.Build(t).Status)
			require.Equal(t, status("second rule"), second.Build(t).Status)
			require.Equal(t, "shared", first.Build(t).Address.City)
		})

		t.Run("gives every value of the type one of the listed values, and each listed value occurs", func(t *testing.T) {
			statuses := map[status]bool{}
			for _, value := range tdb.New[user]().OneOf(status("active"), status("suspended")).BuildMany(t, 100) {
				statuses[value.Status] = true
			}

			require.Equal(t, map[status]bool{"active": true, "suspended": true}, statuses)
		})

		t.Run("keeps its own copy of the listed values", func(t *testing.T) {
			listed := []status{"active"}
			words := []string{"listed"}
			builder := tdb.New[containers]().OneOf(words)
			statuses := tdb.New[user]().OneOf(listed...)

			listed[0] = "changed"
			words[0] = "changed"

			require.Equal(t, status("active"), statuses.Build(t).Status)
			require.Equal(t, []string{"listed"}, builder.Build(t).Words)
		})

		t.Run("lists nil as a value of an interface type", func(t *testing.T) {
			value := tdb.New[containers]().
				UseFunc(func(*gofakeit.Faker) any { return "filled" }).
				OneOf[any](nil).
				Build(t)

			require.Nil(t, value.Any)
		})

		t.Run("applies to an unexported embedded struct, also to the structs it embeds", func(t *testing.T) {
			type origin struct {
				Source string
			}
			type marker struct {
				Note string
			}
			type stamps struct {
				origin
				*marker
				CreatedBy string
			}
			type order struct {
				stamps
				ID string
			}

			value := tdb.New[order]().OneOf(stamps{origin: origin{Source: "import"}, CreatedBy: "system"}).Build(t)

			require.Equal(t, "import", value.Source)
			require.Equal(t, "system", value.CreatedBy)
			require.Nil(t, value.marker)
			require.NotEmpty(t, value.ID)
		})

		t.Run("gives each value its own copy of a listed slice, map or pointer", func(t *testing.T) {
			words := []string{"listed"}
			values := tdb.New[containers]().OneOf(words).BuildMany(t, 2)

			values[0].Words[0] = "changed"

			require.Equal(t, []string{"listed"}, values[1].Words)
			require.Equal(t, []string{"listed"}, words)
		})

		t.Run("panics at the call with no values", func(t *testing.T) {
			require.PanicsWithValue(t,
				`testdatabuilder: OneOf[testdatabuilder_test.status] on testdatabuilder_test.user needs at least one value`,
				func() { tdb.New[user]().OneOf[status]() })
		})
	})

	t.Run("element count", func(t *testing.T) {
		t.Run("gives every slice and map from min to max elements, and both limits occur", func(t *testing.T) {
			lengths := map[int]bool{}
			for _, value := range tdb.New[containers]().ElementCount(0, 2).BuildMany(t, 200) {
				for _, length := range []int{len(value.Items), len(value.Words), len(value.ItemsBySKU)} {
					requireBetween(t, length, 0, 2)
					lengths[length] = true
				}
			}

			require.Equal(t, map[int]bool{0: true, 1: true, 2: true}, lengths)
		})

		t.Run("still makes a slice longer than max for an index in a field path", func(t *testing.T) {
			value := tdb.New[containers]().ElementCount(1, 1).Set("Items[4].SKU", "fifth").Build(t)

			require.Len(t, value.Items, 5)
			require.Equal(t, "fifth", value.Items[4].SKU)
		})

		t.Run("panics at the call when min is above max", func(t *testing.T) {
			require.PanicsWithValue(t,
				`testdatabuilder: ElementCount(5, 1) on testdatabuilder_test.containers needs 0 <= min <= max`,
				func() { tdb.New[containers]().ElementCount(5, 1) })
		})

		t.Run("panics at the call for a negative limit", func(t *testing.T) {
			require.PanicsWithValue(t,
				`testdatabuilder: ElementCount(-1, 2) on testdatabuilder_test.containers needs 0 <= min <= max`,
				func() { tdb.New[containers]().ElementCount(-1, 2) })
		})
	})
}

func requireBetween[N cmp.Ordered](t *testing.T, value, low, high N) {
	t.Helper()
	require.Truef(t, value >= low && value <= high, "%v is not from %v to %v", value, low, high)
}
