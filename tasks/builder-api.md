# Builder API: implementation tasks

## Contents
1. Task 1: Replace the old builder with New, With, Build and BuildMany over a fill of scalar and struct fields
2. Task 2: Fill pointers, slices, maps and arrays, and stop a struct that contains itself at 2 levels
3. Task 3: Set, SetFunc and SetZero a field by its field path
4. Task 4: Give each test one seeded faker and log the seed when the test fails
5. Task 5: Add the type rules Use, UseFunc and OneOf, and ElementCount
6. Task 6: Write the README with the examples from the proposal

## Story Reference

The user's request: "do these, make logical commits". "These" are Delivery steps 1-5 of the agreed API
proposal at `/Users/david.nguyen/Personal/Code/testdatabuilder/.scratches/api-proposal/proposal.md`
(outside the git tree). The proposal is agreed: build exactly what it says.

User constraints that apply to every task:

- Each task is one commit, and each task leaves `go test -tags=unit ./...` and `go vet ./...` green.
- Every test file starts with the `//go:build unit` line.
- Go test organisation: one umbrella `Test{TypeName}` per type, `t.Run` groups by operation, leaf subtest
  names are full sentences about the observed outcome, assertions with `testify/require`, every leaf
  subtest builds its own fixtures.
- No comments by default, and no package doc comments.
- Files are named for the type they declare; a type and all its methods live in one file; a helper that
  only one type uses is a method of that type.
- The caller pattern is Exported API: tests assert what a caller of the root package observes.

## Boundaries

**Out of scope** (the proposal's non-goals, verbatim):

- Persistence. The library builds values in memory. It does not write rows to a database.
- Every domain rule by default. The library cannot know that `EndDate` comes after `StartDate`. A builder
  states such a rule with a change.

Out of scope, added by this breakdown:

- Defaults for `complex64`, `complex128` and `unsafe.Pointer`. The default values table names none, so
  these fields stay zero.
- A map whose key type has fewer distinct values than the element count (for example `map[bool]T`) gets
  only as many elements as its key type has values. Nothing makes up the difference.
- Changes to `.github/workflows/ci.yml`, `Taskfile.yml` and `Taskfile.test.yml`. CI reads the Go version
  from `go.mod`, so it moves with it.
- An API reference in the README. Step 5 asks for the examples. The tables of the proposal stay in the
  proposal.

**Deferred** (the proposal's "Later, only when a real test needs it" list, and its open questions):

- A check of paths before tests run (a `go vet` tool for `Set`, `SetFunc` and `SetZero` calls with a
  literal path).
- A path for every element, `Items[*].Quantity`.
- Derived fields, a `Derive(func(*T))` step that runs after all changes.
- Values from field names (`Email` gets an email).
- A cache of the fields of each type. The proposal adds one only if a benchmark shows a need.
- Open question 1, the package name: the package stays `testdatabuilder`. The README uses the alias
  `tdb`.
- Open question 2, structs with no exported fields: such a struct (for example `decimal.Decimal`) with no
  type rule stays zero. `Build` does not fail the test.

## Codebase Context

**Module and tooling.** The module is `github.com/hpcsc/testdatabuilder`. `go.mod` says `go 1.22.3` and
requires `github.com/brianvoe/gofakeit/v6 v6.24.0` and `github.com/stretchr/testify v1.8.4`. The local
toolchain is go1.27.4. `Taskfile.test.yml` runs `go test -tags=unit -v ./...`. CI
(`.github/workflows/ci.yml`) reads the Go version from `go.mod`, then runs shellcheck, the unit tests and
govulncheck. The repository has no release tag, so no code outside it depends on any exported name yet.

**The current code, and why `go test -tags=unit ./...` fails** (the proposal's "The current code" table
gives every cause):

- `builder/struct.go:12-14`: `Build` has no return statement, so the `builder` package does not compile.
  Most of the package is a copy of `field.MetadataCollector`.
- `field/metadata_collector.go:58`: `fields = append(fields, m)` sits inside `case reflect.Slice`, so the
  collector returns only slice fields. The collector tests fail.
- `builder.go:12-102`: the old root design. `New` collects a `field.Metadata` tree. `Build` walks the
  value a second time (`setStructFields`, `setField` at `builder.go:49-92`). `Eager()` changes the builder.
  `StringField` stores a generator that nothing reads. The slice count at `builder.go:75` panics when the
  limits are equal and never reaches 5. A slice of a primitive type always gets 1 element
  (`builder.go:84-88`). `int` gets `gofakeit.Int64()`; `bool`, floats, the other integer kinds, maps and
  pointers stay zero.
- `field/primitive_setter_test.go` has no `//go:build unit` line.
- `builder_test.go:30-84` is the existing test style: one `TestBuilder` umbrella with `t.Run` groups and
  `require`. Its "by default leave nested struct zero" and "eager" scenarios describe the old design.

**Reflection precedent in the repo.** `builder.go:49-92` and `field/metadata_collector.go:26-62` walk
struct fields with `reflect`, skip fields that cannot be set, and recurse into nested structs and slices.
Both are deleted by Task 1, but they are the repo's only instance of the walk.

**gofakeit v7** (v7.18.12 is in the module cache). `gofakeit.New(seed uint64)` makes a locked, PCG-backed
`*gofakeit.Faker`. A seed of 0 makes gofakeit pick a random crypto seed that cannot be read back, so a
seed of 0 cannot reproduce data. v7 uses `math/rand/v2`.

**Go 1.27 features the story uses.** Methods with their own type parameter (`Set`, `SetFunc`, `Use`,
`UseFunc`, `OneOf`). `new` with a value (Go 1.26). `testing.TB` has `Attr(key, value string)` (Go 1.25).
Inside `testing/synctest.Test`, `time.Now` is a fake clock fixed at midnight UTC on 2000-01-01, so a test
of "a time in the last year" can run without the real clock.

**Session prototypes** (outside the repo, passed on go1.27.4; evidence, not code to copy):

- `/private/tmp/claude-501/s/834242157481/scratchpad/pathcheck/tdb/path.go` and `tdb/builder.go`: parse a
  path into steps, check it against a type, convert a value, set it through pointers, slices and maps, and
  a builder that copies its change list on every method. 12 passing cases in
  `pathcheck/domain/domain_test.go`, and `pathcheck/domain/nil_test.go` for an explicit type parameter with
  `nil`. Facts about it that the tasks must not inherit: its "fits" check converts the number and back, so
  it accepts a negative number for an unsigned field and an unsigned number above the maximum of a signed
  field; it does not check an index against the length of an array; it accepts a negative index at the
  call; it fills new values with `gofakeit.Struct`, which the proposal rejects; its `Manager` field has a
  `fake:"skip"` tag, so it never meets a struct that contains itself; it has no `SetZero`.
- `/private/tmp/claude-501/s/834242157481/scratchpad/seedcheck/seed_test.go`: `t.Cleanup` with `t.Failed`,
  `t.Logf` and `t.Attr` only for a failed test.

**Words.** The proposal's words table is the vocabulary: builder, field path, change, type rule, seed. The
gofakeit value is the faker. The API already uses `generate` for the function that `SetFunc` and
`UseFunc` take, so the walk that gives every field a value is the fill, never "generate". The packages
`builder` and `field` disappear in Task 1, so their names do not compete.

**Planned layout** (from the proposal): `builder.go` (`Builder` and its methods, `New`, the `Build`
function), `path.go` (the field path), `seed.go` (the faker of each test), `internal/fill/` (the walk and
the default values). The planned design is in `tasks/builder-api.design.yaml`.

## Tasks

### Task 1: Replace the old builder with New, With, Build and BuildMany over a fill of scalar and struct fields

**Behavior:** A test calls `New[T]().Build(t)`, or the `Build` function, and gets a `T` whose fields of the
scalar kinds in the default values table and of nested and embedded structs hold random values. `With`
changes run after the fill. `BuildMany` returns many values. The old `Eager`/`StringField` design and the
`builder/` and `field/` packages are gone, `go.mod` requires Go 1.27 and gofakeit v7, and the unit suite is
green again.

**Acceptance Criteria:**
- [x] `go.mod` says `go 1.27` (or `go 1.27.0`) and requires `github.com/brianvoe/gofakeit/v7`. `go.mod`
      and `go.sum` no longer list gofakeit v6.
- [x] The directories `builder/` and `field/` do not exist, and no Go file in the module names `Eager`,
      `StringField`, `MetadataCollector` or `field.Metadata`.
- [x] The walk over the value lives in `internal/fill`. The root package exports no name that the
      proposal's API section does not list.
- [x] A field of string kind, also of a named string type, gets a non-empty random word.
- [x] A field of any integer kind gets a value from 1 to 1000. For a kind whose maximum is below 1000,
      the value is from 1 to that maximum.
- [x] A `float32` or `float64` field gets a value from 1 to 1000 with 2 decimal places (for `float32`,
      the nearest `float32` to such a value).
- [x] Over repeated builds, a `bool` field is `true` in some values and `false` in others.
- [x] A `time.Time` field is in the year before the current time, its location is UTC, and it has no part
      below a microsecond.
- [x] A `time.Duration` field is from 1 second to 1 hour.
- [x] Every exported field of a nested struct and of an embedded struct is filled, at all levels.
      Unexported fields stay zero. A field whose struct type has no exported fields (for example
      `sync.Mutex`) stays zero, and `Build` does not panic.
- [x] `With` changes run after the fill, in the order of the calls. The changes given to `Build` run
      after the changes of the builder.
- [x] `With` returns a new builder. The builder that it was called on builds values without the change.
      Two builders made from the same builder do not see each other's changes.
- [x] `BuildMany(t, n, changes...)` returns `n` values. Each value is filled on its own, and each gets the
      same changes. `n` of 0 gives an empty slice.
- [x] The `Build` function gives the same result as `New[T]().Build(t, changes...)`. Go infers `T` from a
      change, and a test with no change gives `T` explicitly.
- [x] Every test file starts with `//go:build unit`.
- [x] `go test -tags=unit ./...` and `go vet ./...` pass.

**Affected Files/Modules:**
- `go.mod`, `go.sum` — Go 1.27, gofakeit v7 in place of v6
- `builder.go` — replaced: `Builder`, `New`, `With`, `Build`, `BuildMany` and the `Build` function
- `builder_test.go` — replaced: `TestBuilder` for the behaviour above
- `internal/fill/walker.go` — new: `Walker`, the walk over a value and the defaults of the scalar kinds
  and structs
- `builder/` — deleted
- `field/` — deleted

**Patterns to Follow:**
- `builder.go:49-92` for the reflection walk over struct fields
- `field/metadata_collector.go:26-62` for skipping fields that cannot be set
- `builder_test.go:30-84` for the `TestBuilder` umbrella, `t.Run` groups and the build tag
- Session prototype `/private/tmp/claude-501/s/834242157481/scratchpad/pathcheck/tdb/builder.go:11-21` for
  a builder that copies its change list on every method
- The test of the `time.Time` default runs inside `testing/synctest.Test`, so it reads the fake clock and
  the design names no clock.

**Testable:** Yes — through `New`, `With`, `Build`, `BuildMany` and the `Build` function of the root
package.

**Certainty:** medium — `builder.go:49-92` walks struct fields with reflection, but it reads a collected
metadata tree and the global faker; this walk reads the type as it goes, takes a faker instance, and the
builder copies itself on every method.

**Blast radius:** low — it deletes untagged packages and fixes the API that the proposal agreed; no release
tag exists, so nothing outside the repo depends on these names yet.

**Verification:** `go test -tags=unit ./...` and `go vet ./...` pass; `go doc -all .` lists only names
from the proposal's API.

**Depends on:** None

### Task 2: Fill pointers, slices, maps and arrays, and stop a struct that contains itself at 2 levels

**Behavior:** `Build` gives every kind of field in the proposal's default values table its default.
Pointers point to filled values, slices and maps have 1 to 5 filled elements, every array element is
filled, and interface, func and channel fields are nil. A struct type that contains itself is filled 2
levels deep, and `Build` returns.

**Acceptance Criteria:**
- [x] Every row of the proposal's "Default values" table holds for a field of that kind. It also holds
      when the element of a pointer, slice, array or map is itself a pointer, slice, array, map or struct
      (for example a slice of pointers to structs, or a map of slices).
- [x] A pointer field is not nil, and the value it points to is filled.
- [x] A slice field and a map field have 1 to 5 elements, and every element is filled. Over repeated
      builds, both 1 and 5 occur.
- [x] A map's keys get the default of the key type. A key that repeats does not lower the element count,
      except for a key type with fewer distinct values than the count (such as `bool`). That map gets as
      many elements as its key type has values, and `Build` returns.
- [x] Every element of an array field is filled.
- [x] Interface, func and channel fields are nil.
- [x] Fields of a kind that the table does not name (`complex64`, `complex128`, `unsafe.Pointer`) stay
      zero, and `Build` does not panic.
- [x] A struct type that contains itself, through a pointer, a slice or a map, is filled 2 levels deep:
      the value that `Build` returns and one nested value of the same type are filled, and in that nested
      value the pointer, slice or map that leads to a third value of the type is nil.
- [x] The same limit holds when a type contains itself through another struct type, and `Build` returns
      for every such type.
- [x] Every test file starts with `//go:build unit`.
- [x] `go test -tags=unit ./...` and `go vet ./...` pass.

**Affected Files/Modules:**
- `internal/fill/walker.go` — the pointer, slice, map and array kinds, the element count of 1 to 5, and
  the 2-level limit
- `builder_test.go` — `TestBuilder` scenarios for the behaviour above

**Patterns to Follow:**
- `builder.go:71-90` for the old slice fill; the count bug at `builder.go:75` and the one-element rule at
  `builder.go:84-88` are what the default values table replaces
- `Walker` from Task 1

**Testable:** Yes — through `New[T]().Build(t)` with test types that have each shape.

**Certainty:** low — no instance of a depth limit for a struct that contains itself exists here or in the
session prototypes (the path prototype avoids it with a `fake:"skip"` tag); this task decides how levels
are counted, also for a type that reaches itself through another type.

**Blast radius:** low — an internal walk; a wrong default changes generated test data, not anything a
consumer outside the repo stores or reads.

**Verification:** `go test -tags=unit ./...` and `go vet ./...` pass.

**Depends on:** Task 1

### Task 3: Set, SetFunc and SetZero a field by its field path

**Behavior:** A test names a field with a field path and gives it a value (`Set`), a value from the faker
(`SetFunc`), or the zero value (`SetZero`). The path and the type of the value are checked at the call,
which panics with the messages of the proposal. At `Build`, the path goes through nil pointers, short
slices and missing map keys, and fills each value that it makes.

**Acceptance Criteria:**
- [x] Every row of the proposal's field path "Syntax" table sets the field that it names. An index can
      follow another index (for example a slice of slices, or a map of slices).
- [x] `Set` panics at the call, not at `Build`, for every row of the proposal's "What `Set` checks when a
      test calls it" table: with the message in the table for each row that gives one, with a message that
      gives the length of the array for an index outside an array, and with a message that gives the type
      of the key for a map whose keys are not of a string kind.
- [x] Every other path that does not name a field that `T` can reach panics at the call, with a message
      that starts `testdatabuilder: path "<path>" on <T>:`. This includes a path that does not parse
      (empty, an empty part, an unclosed or empty index, text after an index), an index on a slice or
      array that is not a whole number of 0 or more, and a field name after a value that is not a struct.
- [x] `Set` accepts the values in the proposal's "Which values `Set` accepts" list, and panics with the
      wrong-type message for every other value. Assignable values include a whole struct, the slice that
      `BuildMany` returns, and a typed nil pointer.
- [x] A number for a number field is accepted only when it fits exactly. A negative number for an unsigned
      field, an unsigned number above the maximum of a signed field, and a number with a fraction for an
      integer field each panic with the does-not-fit message.
- [x] At `Build`, a nil pointer on the path gets a new filled value. This includes an embedded pointer
      that a promoted field goes through.
- [x] At `Build`, a slice that is too short gets filled elements up to the index, and keeps the elements
      it had.
- [x] At `Build`, a missing map key, also in a nil map, gets a filled element, and then the field in it is
      set. An element that was already in the map keeps its other fields.
- [x] A path can go below the 2-level limit of a struct that contains itself.
- [x] The function given to `SetFunc` gets the faker that `Build` fills with. A value type that the field
      cannot take panics at the call with a message that starts `testdatabuilder: SetFunc("<path>") on
      <T>:`. A number from the function that does not fit fails the test at `Build` with the
      does-not-fit message.
- [x] `SetZero` sets the zero value of the field at the path (nil, `""`, 0, `false`, or a zero struct). It
      checks the path at the call as `Set` does.
- [x] `Set`, `SetFunc`, `SetZero` and `With` changes run in the order of the calls, so a later change of
      the same field wins. The changes given to `Build` run last.
- [x] `Set`, `SetFunc` and `SetZero` return a new builder. The builder they were called on is unchanged.
- [x] `Set` and `SetFunc` are methods with their own type parameter, which Go infers at the call.
- [x] Every test file starts with `//go:build unit`.
- [x] `go test -tags=unit ./...` and `go vet ./...` pass.

**Affected Files/Modules:**
- `path.go` — new: `fieldPath`, which parses a field path, checks it against a type, converts a value for
  the field, and sets the value at the path
- `builder.go` — `Set`, `SetFunc` and `SetZero`; a change can use the walk to fill the values that a path
  makes
- `builder_test.go` — `TestBuilder` groups for `Set`, `SetFunc` and `SetZero`

**Patterns to Follow:**
- Session prototype `/private/tmp/claude-501/s/834242157481/scratchpad/pathcheck/tdb/path.go` for path
  parsing, checking, conversion and setting
- Session prototype `/private/tmp/claude-501/s/834242157481/scratchpad/pathcheck/tdb/builder.go:23-56` for
  `Set` and `SetFunc` as methods with their own type parameter
- Session prototype `/private/tmp/claude-501/s/834242157481/scratchpad/pathcheck/domain/domain_test.go`
  for the panic messages and the cases that passed
- The change list and copy of `Builder` from Task 1, and `Walker` from Task 2

**Testable:** Yes — through `Set`, `SetFunc`, `SetZero` and `Build`.

**Certainty:** medium — the session prototype parses, checks, converts and sets paths with 12 passing
cases, but it is outside the repo, fills with `gofakeit.Struct` instead of the walk, and does not cover
`SetZero`, array bounds, negative indexes, numbers that change sign, or a nil embedded pointer.

**Blast radius:** low — the API shape and the messages are agreed in the proposal and nothing outside the
repo depends on them yet; the conversion rules change only test data.

**Verification:** `go test -tags=unit ./...` and `go vet ./...` pass.

**Depends on:** Task 2

### Task 4: Give each test one seeded faker and log the seed when the test fails

**Behavior:** The first `Build` in a test picks a seed and makes the faker of that test from it. Every
later `Build` in the same test uses that faker. `TESTDATABUILDER_SEED` replaces the picked seed. When the
test fails, it logs the seed with the command to run it again, and records the seed with `t.Attr`. A test
that passes logs nothing.

**Acceptance Criteria:**
- [x] Every `Build` and `BuildMany` in one test, also an inner `Build(t)` in the argument of a `Set`, and
      every function given to `SetFunc`, uses the faker of that test.
- [x] Each subtest has its own seed.
- [x] When `TESTDATABUILDER_SEED` has a value, every test uses that seed. The same test code then builds
      equal values each time it runs.
- [x] Running a test again with `TESTDATABUILDER_SEED` set to the seed that a failed run logged builds the
      same values as the failed run.
- [x] A `TESTDATABUILDER_SEED` value that is not a whole number from 1 to the maximum `uint64` fails the
      test with a message that names `TESTDATABUILDER_SEED`.
- [x] When a test that called `Build` fails, its output has the line
      `testdatabuilder: seed N. Run again with TESTDATABUILDER_SEED=N` one time, however many times the
      test called `Build`, and the test records the attribute `testdatabuilder.seed` with the value `N`.
- [x] A test that passes logs no seed and records no attribute.
- [x] Parallel tests that build from one shared package-level builder pass with
      `go test -race -tags=unit ./...`.
- [x] Every test file starts with `//go:build unit`.
- [x] `go test -tags=unit ./...` and `go vet ./...` pass.

**Affected Files/Modules:**
- `seed.go` — new: `seeds`, the faker of each test, the seed from `TESTDATABUILDER_SEED`, and the log and
  attribute on failure
- `builder.go` — `Build` and `BuildMany` take the faker of the test
- `builder_test.go` — `TestBuilder` scenarios for the behaviour above

**Patterns to Follow:**
- Session prototype `/private/tmp/claude-501/s/834242157481/scratchpad/seedcheck/seed_test.go:5-13` for
  `t.Cleanup` with `t.Failed`, `t.Logf` and `t.Attr`
- `Build` and `BuildMany` from Task 1, and `SetFunc` from Task 3

**Testable:** Yes — through `Build`, `BuildMany` and `SetFunc` with a `testing.TB` that the test controls.

**Certainty:** medium — the session prototype shows the log and the attribute only for a failed test, but
with one fixed seed; one faker for each `testing.TB` shared by many `Build` calls and parallel tests, the
environment override, and observing a failed test's log from a test that passes have no instance.

**Blast radius:** low — the log line, the attribute key and the variable name are read by people and CI
tools, but no release exists yet, so no tool reads them.

**Verification:** `go test -tags=unit ./...`, `go test -race -tags=unit ./...` and `go vet ./...` pass.

**Depends on:** Task 3

### Task 5: Add the type rules Use, UseFunc and OneOf, and ElementCount

**Behavior:** A builder states a type rule for every value of one Go type: from another builder (`Use`),
from a function that gets the faker of the test (`UseFunc`), or from a list (`OneOf`). `ElementCount`
changes how many elements the fill gives each slice and map. All four check their arguments at the call
and return a new builder.

**Acceptance Criteria:**
- [ ] With `Use(other)`, every value of the type of `other` that the fill makes comes from `other`, with
      the changes and type rules of `other`, and from the faker of the test.
- [ ] With `UseFunc(generate)`, every value of the type that `generate` returns comes from `generate`,
      which gets the faker of the test. The same seed gives the same values.
- [ ] With `OneOf(values...)`, every value of that type is one of the values, and over repeated builds
      each listed value occurs. `OneOf()` with no values panics at the call.
- [ ] A type rule reaches every value of its type that the fill makes, at any depth: a field, the value
      behind a pointer, and an element of a slice, array or map. This includes the values that `Build`
      fills for a field path.
- [ ] A type rule works for a type of any kind, also a struct that has only unexported fields and the
      kinds whose default is nil.
- [ ] A type rule for `T` applies to the values of type `T` inside `T`, not to the value that `Build`
      returns.
- [ ] A type rule applies wherever it is in the chain. A type rule added after a `Set` still applies to the
      fill, and the `Set` still wins over it.
- [ ] A later type rule for the same type wins over an earlier one, whichever of `Use`, `UseFunc` and
      `OneOf` made each. A type rule added in a test replaces the rule of a shared builder for that type,
      and the shared builder does not change.
- [ ] With `ElementCount(min, max)`, every slice and map that the fill of this builder makes has from
      `min` to `max` elements, and both limits occur. A builder given to `Use` keeps its own element
      count. An index in a field path still makes a slice longer than `max`.
- [ ] `ElementCount` with `min` greater than `max`, or with a negative limit, panics at the call.
- [ ] `Use`, `UseFunc`, `OneOf` and `ElementCount` return a new builder. The builder they were called on is
      unchanged.
- [ ] The root package exports exactly the 13 names of the proposal's API section, and `Use`, `UseFunc`
      and `OneOf` are methods with their own type parameter.
- [ ] Every test file starts with `//go:build unit`.
- [ ] `go test -tags=unit ./...` and `go vet ./...` pass.

**Affected Files/Modules:**
- `builder.go` — `Use`, `UseFunc`, `OneOf` and `ElementCount`, and the type rules and element count that a
  builder holds
- `internal/fill/walker.go` — a type rule comes before the default, and the element count comes from the
  builder
- `builder_test.go` — `TestBuilder` groups for `Use`, `UseFunc`, `OneOf` and `ElementCount`

**Patterns to Follow:**
- `Walker` from Task 2
- `Set` and `SetFunc` from Task 3 for methods with their own type parameter
- The faker of each test from Task 4

**Testable:** Yes — through `Use`, `UseFunc`, `OneOf`, `ElementCount` and `Build`.

**Certainty:** low — no instance of a rule for a type exists here or in the session prototypes; this task
decides how a rule reaches the values that `Build` fills for a path, how a used builder keeps its own
element count, and that a rule for `T` does not replace the returned value.

**Blast radius:** low — the API shape is agreed in the proposal and nothing outside the repo depends on it
yet; the rules change only test data.

**Verification:** `go test -tags=unit ./...` and `go vet ./...` pass; `go doc -all .` lists the 13 names.

**Depends on:** Task 3, Task 4

### Task 6: Write the README with the examples from the proposal

**Behavior:** A reader of `README.md` sees how a test uses the library, with the examples of the proposal,
and what the library needs from the project.

**Acceptance Criteria:**
- [ ] `README.md` shows every example under the proposal's "How a test uses the library" section, and
      imports the library with the alias `tdb`.
- [ ] Every example calls only names that the root package exports, with the signatures that
      `go doc -all .` shows.
- [ ] `README.md` states that the library needs Go 1.27, so the `go.mod` of a project that uses it must say
      `go 1.27` or later, and that `SetFunc` and `UseFunc` get a gofakeit v7 faker.
- [ ] `README.md` gives the command that runs a failed test again with `TESTDATABUILDER_SEED`.
- [ ] `go test -tags=unit ./...` and `go vet ./...` pass.

**Affected Files/Modules:**
- `README.md` — replaced

**Patterns to Follow:**
- `README.md` (the current one-line file)
- The proposal, lines 63-205, for the examples
- The API as built in Task 5

**Testable:** No — documentation only.

**Certainty:** high — the text is the agreed proposal's examples, and the API it shows exists after Task 5.

**Blast radius:** low — documentation.

**Verification:** read `README.md` against the proposal and against `go doc -all .`.

**Depends on:** Task 5

## Summary

- **Total:** 6 tasks.
- **Ordering:** the proposal's 5 delivery steps, in order. Step 1 is split in two (Tasks 1 and 2), because
  it combines a dependency upgrade, the deletion of two packages, a new API and the whole default values
  table. Task 1 makes the suite green with the API and the scalar and struct defaults. Task 2 completes the
  table and the 2-level limit, which is the part of step 1 with no precedent. Steps 2 to 5 are one task
  each (Tasks 3 to 6), as the user asked. Each task depends on the one before it, so the order is also the
  dependency order.
- **Coverage:** every point of Delivery steps 1-5 is covered: Go 1.27 and gofakeit v7, the walk with all
  defaults and the 2-level limit, `New`, `With`, `Build`, `BuildMany` and the `Build` function, the
  deletion of `builder/` and `field/` (Tasks 1-2); field paths, `Set`, `SetFunc` and `SetZero` (Task 3);
  the seed, the log and the attribute (Task 4); `Use`, `UseFunc`, `OneOf` and `ElementCount` (Task 5); the
  README (Task 6). The proposal's "Later" list and its two open questions are deferred; see Boundaries.
- **Decisions this breakdown made where the proposal is silent:** a number from a `SetFunc` function that
  does not fit fails the test at `Build` (rather than a panic that stops the test binary); a
  `TESTDATABUILDER_SEED` value that is not a whole number from 1 up fails the test; `ElementCount` with a
  negative limit panics; a type rule for `T` does not replace the value that `Build` returns; integer
  kinds whose maximum is below 1000 get 1 to that maximum; complex and `unsafe.Pointer` fields stay zero.
- **Blast radius:** every task is low. The module has no release tag, so its exported names, the seed log
  line, the `testdatabuilder.seed` attribute and the `TESTDATABUILDER_SEED` name have no consumer outside
  the repo yet. They become a public contract at the first tag.
