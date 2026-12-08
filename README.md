# testdatabuilder

testdatabuilder builds test data for Go tests. It fills every field of a value with random data. A test
then sets only the fields that the test is about.

```go
user := fixture.User.Set("Status", domain.StatusSuspended).Build(t)
```

The test states one fact: the user is suspended. The builder fills all other fields.

## Requirements

- Go 1.27 or later. `Set`, `SetFunc`, `Use`, `UseFunc` and `OneOf` are methods with their own type
  parameter, and Go allows these from Go 1.27. The `go.mod` file of your project must say `go 1.27` or
  later.
- `SetFunc` and `UseFunc` give your function a `*gofakeit.Faker` from `github.com/brianvoe/gofakeit/v7`.

## Install

```sh
go get github.com/hpcsc/testdatabuilder
```

The examples import the package with the alias `tdb`:

```go
import tdb "github.com/hpcsc/testdatabuilder"
```

## Shared builders

Put the builders of your project in one package, for example `fixture`. Do not call it `testdata`. The
`go` tool ignores directories with that name.

```go
package fixture

var Address = tdb.New[domain.Address]().Set("Country", "AU")

var User = tdb.New[domain.User]().
	Use(Address).
	OneOf(domain.StatusActive, domain.StatusSuspended)

var LineItem = tdb.New[domain.LineItem]().
	SetFunc("Quantity", func(f *gofakeit.Faker) int { return f.IntRange(1, 10) })

var Order = tdb.New[domain.Order]().
	Use(User).
	Use(LineItem).
	UseFunc(func(f *gofakeit.Faker) domain.Money {
		return domain.NewMoney(int64(f.IntRange(100, 100_000)), "AUD")
	})
```

- `Use(Address)`: every `domain.Address` inside a `User` comes from the `Address` builder.
- `OneOf(...)`: every `domain.Status` is one of the listed values, not a random string.
- `SetFunc(...)`: every `Quantity` is from 1 to 10. The value comes from the seed of the test.
- `UseFunc(...)`: every `domain.Money` comes from the function. `Money` has unexported fields, so the
  library cannot fill it with reflection.

A builder does not change after you make it. Each method returns a new builder. Therefore tests can
share a builder in a package variable, also when they run in parallel.

`Set` and `OneOf` keep their own copy of the value that the test gives, and each value that `Build`
returns gets its own copy again. So a test can change the value that it gets, and a later change to the
value that it gave does not reach the builder. The copy covers the exported fields at all levels. Data
behind an unexported field, for example the digits inside a `*big.Int`, stays shared.

## Fields of the value

```go
user := fixture.User.
	Set("Name", "Ada Lovelace").
	Set("Nickname", new("Ada")).
	Set("Admin", false).
	Set("Address.City", "Sydney").
	Set("Manager.Name", "Grace Hopper").
	Set("Labels[team]", "payments").
	SetZero("DeletedAt").
	Build(t)
```

- `Set("Admin", false)` sets `false`. A zero value is a value like any other.
- `"Manager.Name"`: if `Manager` is nil, `Build` makes a new `User`, fills it with random data, and then
  sets `Name`.
- `Nickname` is a `*string`. Since Go 1.26, `new` takes a value, so a test needs no helper function to
  make a pointer.
- `SetZero` sets the zero value of the field: nil, `""`, `0` or `false`. `Set("DeletedAt", nil)` does
  not compile, because Go cannot get the type of the value from `nil`.

## Field paths

| Path | Selects |
| --- | --- |
| `Name` | A field of the value |
| `CreatedAt` | A field of an embedded struct, by its promoted name |
| `Address.City` | A field of a nested struct |
| `Manager.Name` | A field behind a pointer |
| `Items[0].Quantity` | A field of a slice or array element |
| `Labels[team]` | A map element. The map must have keys of a string kind. |
| `Homes[sydney].City` | A field of a map element |

Field names are the Go names of exported fields, with the same case.

The compiler does not check a field path. Therefore `Set`, `SetFunc` and `SetZero` check the path and
the type of the value when the test calls them. A wrong path panics at that call, with a message that
names the path and the type, and lists the exported fields when a field does not exist:

```text
testdatabuilder: path "Emial" on domain.User: domain.User has no exported field "Emial". Fields: Name, Email, ...
testdatabuilder: Set("Admin") on domain.User: the field is bool, but the value is string
```

A wrong path in a shared builder panics when the test binary starts. A wrong path in a test panics on
the first run of that test.

`Set` accepts these values:

- A value that Go can assign to the field.
- A string for a field of a named string type, and a bool for a field of a named bool type.
- A number for an integer field, when the number is a whole number in the range of the field.
- A number for a float field, when the number is in the range of the field. The field gets the nearest
  value, as Go does for a constant.

At `Build`, a nil pointer on the path gets a new filled value. A slice that is too short gets filled
elements up to the index. A map key that is not in the map gets a filled element.

## Nested values

A nested value comes from its own builder. The inner `Build(t)` uses the seed of the same test.

```go
order := fixture.Order.
	Set("Customer", fixture.User.Set("Status", domain.StatusSuspended).Build(t)).
	Set("Items", fixture.LineItem.BuildMany(t, 2)).
	Build(t)
```

A path can also set one field of an element, with no inner builder:

```go
order := fixture.Order.
	Set("Customer.Status", domain.StatusSuspended).
	Set("Items[0].Quantity", 3).
	Build(t)
```

## Many fields at once

A change is a plain Go function. The compiler checks every field in it.

```go
user := fixture.User.
	With(func(u *domain.User) {
		u.Email = "not-an-email"
		u.Address.Country = "NZ"
	}).
	Build(t)
```

## A type rule for one test

A type rule in a test replaces the type rule of the shared builder for the same type. The shared
builder does not change.

```go
order := fixture.Order.
	UseFunc(func(f *gofakeit.Faker) domain.Money {
		return domain.NewMoney(int64(f.IntRange(100, 100_000)), "USD")
	}).
	Build(t)
```

A type rule applies to every value of its type, at any depth, but not to the value that `Build`
returns. A later type rule for the same type wins over an earlier one. A `Set` wins over a type rule.
A builder given to `Use` builds its values with its own type rules, so the type rules of the outer
builder do not reach inside those values.

## Named variants

A named variant is a package variable.

```go
var SuspendedUser = User.Set("Status", domain.StatusSuspended)
```

```go
user := fixture.SuspendedUser.Set("Name", "Ada Lovelace").Build(t)
```

## Many values

```go
users := fixture.SuspendedUser.BuildMany(t, 3)
```

Each of the 3 users gets the same changes. For a value that depends on the position in the list, write
a loop.

`ElementCount(min, max)` sets how many elements the fill gives each slice and map. The default is 1 to
5.

## One value of a type with no builder

```go
req := tdb.Build(t, func(r *api.CreateUserRequest) {
	r.Email = "not-an-email"
})
```

Go gets the type from the change. With no change, give the type: `tdb.Build[api.CreateUserRequest](t)`.

## Default values

| Kind of field | Default |
| --- | --- |
| `string` | A random word |
| `int`, `uint` and the other integer kinds | 1 to 1000, or 1 to the maximum of an 8-bit kind |
| `float32`, `float64` | 1 to 1000, with 2 decimal places |
| `bool` | `true` or `false` |
| `time.Time` | A time in the year before the start of the current day, in UTC, to the microsecond |
| `time.Duration` | 1 second to 1 hour |
| struct | Every exported field, at all levels, also the promoted fields of an unexported embedded struct |
| pointer | Not nil. It points to a filled value. |
| slice, map | 1 to 5 elements |
| array | Every element |
| interface, func, channel | nil |
| unexported field | The zero value |

A type that contains itself, for example a tree node, is filled 2 levels deep. Below that level, the
pointer, slice or map that leads to it stays nil. This is also true for a map, slice or pointer type
that contains itself, for example `type tree map[string]tree`.

## A failed test

Each package of a `go test` run has one seed: the value of `TESTDATABUILDER_SEED`, or one random seed
when the variable has no value. Each test makes its faker from that seed and its full name, so each
test and each subtest gets its own values. Every `Build` in a test uses the faker of that test. Give
each `Build` the `t` of the test that it builds for.

The first `Build` in a test logs the seed. `go test` shows the log of a test only when the test fails,
or with `-v`:

```text
--- FAIL: TestCheckout/suspended_customer_cannot_check_out (0.00s)
    checkout_test.go:28: testdatabuilder: seed 8734512. Run again with TESTDATABUILDER_SEED=8734512
    checkout_test.go:31: expected ErrCustomerSuspended, got nil
```

Run the test again with that seed to build the same data:

```sh
TESTDATABUILDER_SEED=8734512 go test -run 'TestCheckout/suspended' ./checkout
```

The rerun builds the same values for the test and for each of its subtests, also when a subtest uses
data that its parent test built. When tests in two packages fail, each package logs its own seed, so
run each package again with its own seed. `go test -json` also gives the seed of each test that builds
a value as the test attribute `testdatabuilder.seed`.

The same seed builds the same data while the code stays the same and the test runs on the same day in
UTC. In one package of a `go test` run, a test with the same name gets the same data each time, also
with `-count`.
A function given to `SetFunc` or `UseFunc` builds the same data only if it takes its random values from
the faker that it gets.
