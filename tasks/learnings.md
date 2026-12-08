# Implementation learnings

## Test command and mutants need the unit build tag
- Type: constraint
- Recorded: 2026-12-08
- Observed: this run
- Learning: Every test file has //go:build unit, so the suite is go test -tags=unit ./... (task test:unit); the detected task test does not exist. clerk mutants reports every package as NOT COVERED unless .mutants.yml sets go.tags: [unit].
- Apply when: Running the suite, recording a receipt, or running clerk mutants in testdatabuilder

## Declare test types inside the subtest in builder_test.go
- Type: pattern
- Recorded: 2026-12-08
- Observed: this run
- Learning: All tests live in one TestBuilder umbrella in builder_test.go, so every task touches that file and clerk fixup mark is ambiguous; name the target with --onto. A fixup that adds top-level test types or imports conflicts on fold, so declare a test-only type inside the subtest that uses it.
- Apply when: Folding a fix into an earlier task commit in testdatabuilder, or adding test types for a new scenario

## Plan the reflection edge cases as criteria
- Type: recurring-finding
- Recorded: 2026-12-08
- Observed: this run
- Learning: Three audit rounds found the same family of gaps in the reflection walk, fill and copy: unexported embedded structs (also nested and as pointers), named self-referential containers such as type t map[string]t, pointer, map and slice cycles, and pointer map keys. A breakdown for code that walks user types with reflect needs a criterion for each of these, and its certainty is low.
- Apply when: Decomposing or building any task in testdatabuilder that walks, fills, copies or sets values of arbitrary user types with reflect

## A builder copies every value that a caller gives it
- Type: convention
- Recorded: 2026-12-08
- Observed: this run
- Learning: Shared builders are package variables used by parallel tests, so any value that a builder stores from a caller (Set, OneOf, and any future option) is deep-copied at the call and again at each Build with Builder.copyOf; a stored slice, map or pointer that is not copied makes builders leak changes and can stop parallel tests with concurrent map writes.
- Apply when: Adding a builder method or option in testdatabuilder that keeps a value from the caller

## The fill must compile on 32-bit targets
- Type: constraint
- Recorded: 2026-12-08
- Observed: this run
- Learning: internal/fill uses int64 arithmetic (Walker.int64Between) for durations, integer limits and times, because int(time.Hour) and math.MaxInt64 as int overflow on 386, arm and mips; check with GOOS=linux GOARCH=386 go vet -tags=unit ./....
- Apply when: Adding a default or a random range to internal/fill in testdatabuilder
