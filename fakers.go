package testdatabuilder

import (
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"sync"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
)

const seedVariable = "TESTDATABUILDER_SEED"

var testFakers = fakers{
	runSeed: sync.OnceValue(func() uint64 { return rand.Uint64N(math.MaxUint64) + 1 }),
}

type fakers struct {
	byTest  sync.Map
	runSeed func() uint64
}

func (f *fakers) loadOrStart(t testing.TB) (*gofakeit.Faker, error) {
	t.Helper()
	if faker, found := f.byTest.Load(t); found {
		return faker.(*gofakeit.Faker), nil
	}
	seed, err := f.pickSeed()
	if err != nil {
		return nil, err
	}
	faker, found := f.byTest.LoadOrStore(t, gofakeit.New(f.fakerSeed(seed, t.Name())))
	if !found {
		t.Attr("testdatabuilder.seed", strconv.FormatUint(seed, 10))
		t.Logf("testdatabuilder: seed %d. Run again with %s=%d", seed, seedVariable, seed)
		t.Cleanup(func() { f.byTest.Delete(t) })
	}
	return faker.(*gofakeit.Faker), nil
}

func (f *fakers) pickSeed() (uint64, error) {
	text := os.Getenv(seedVariable)
	if text == "" {
		return f.runSeed(), nil
	}
	seed, err := strconv.ParseUint(text, 10, 64)
	if err != nil || seed == 0 {
		return 0, fmt.Errorf("testdatabuilder: %s must be a whole number from 1 to %d, not %q",
			seedVariable, uint64(math.MaxUint64), text)
	}
	return seed, nil
}

func (f *fakers) fakerSeed(seed uint64, testName string) uint64 {
	name := fnv.New64a()
	_, _ = io.WriteString(name, testName)
	return rand.New(rand.NewPCG(seed, name.Sum64())).Uint64N(math.MaxUint64) + 1
}
