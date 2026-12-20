package db

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestBackendsMatchSortedModel runs random writes, deletes and batches on each
// backend and checks every read and iteration against a sorted in-memory
// model. It pins the ordering and range rules that state stores depend on, so
// a change in a backend's dependency (google/btree, goleveldb, pebble) that
// alters them fails here.
func TestBackendsMatchSortedModel(t *testing.T) {
	for backend := range backends {
		backend := backend
		t.Run(string(backend), func(t *testing.T) {
			name := fmt.Sprintf("model_%x", randStr(12))
			dir := os.TempDir()
			db, err := NewDB(name, backend, dir)
			require.NoError(t, err)
			defer cleanupDBDir(dir, name)
			defer db.Close()

			// A fixed seed keeps the operations the same on every run.
			rng := rand.New(rand.NewSource(42))
			model := map[string][]byte{}

			for step := 0; step < 2000; step++ {
				switch op := rng.Intn(10); {
				case op < 5:
					key, value := modelKey(rng), modelValue(rng)
					require.NoError(t, db.Set(key, value))
					model[string(key)] = value
				case op < 7:
					key := modelKey(rng)
					require.NoError(t, db.Delete(key))
					delete(model, string(key))
				case op < 8:
					batch := db.NewBatch()
					for i := rng.Intn(8); i > 0; i-- {
						key := modelKey(rng)
						if rng.Intn(3) == 0 {
							require.NoError(t, batch.Delete(key))
							delete(model, string(key))
						} else {
							value := modelValue(rng)
							require.NoError(t, batch.Set(key, value))
							model[string(key)] = value
						}
					}
					require.NoError(t, batch.Write())
					require.NoError(t, batch.Close())
				default:
					key := modelKey(rng)
					got, err := db.Get(key)
					require.NoError(t, err)
					want, ok := model[string(key)]
					has, err := db.Has(key)
					require.NoError(t, err)
					require.Equal(t, ok, has, "Has(%x)", key)
					if ok {
						require.Equal(t, want, got, "Get(%x)", key)
					} else {
						require.Nil(t, got, "Get(%x) of a missing key", key)
					}
				}

				if step%100 == 0 {
					checkModelRanges(t, db, model, rng)
				}
			}
			checkModelRanges(t, db, model, rng)
		})
	}
}

// TestBackendsIterateInByteOrder checks that keys of different lengths sort
// in plain byte order: a key sorts before every longer key that starts with it.
func TestBackendsIterateInByteOrder(t *testing.T) {
	keys := [][]byte{
		{0x00},
		{0x00, 0x00},
		{0x00, 0xff},
		{0x01},
		[]byte("a"),
		[]byte("a\x00"),
		[]byte("a\x00\x00"),
		[]byte("a\x01"),
		[]byte("ab"),
		[]byte("abc"),
		[]byte("b"),
		{0x7f},
		{0x80},
		{0xfe, 0xff},
		{0xff},
		{0xff, 0x00},
		{0xff, 0xff, 0xff},
	}
	for backend := range backends {
		backend := backend
		t.Run(string(backend), func(t *testing.T) {
			name := fmt.Sprintf("order_%x", randStr(12))
			dir := os.TempDir()
			db, err := NewDB(name, backend, dir)
			require.NoError(t, err)
			defer cleanupDBDir(dir, name)
			defer db.Close()

			// Insert in a shuffled order so the result does not depend on it.
			for _, i := range rand.New(rand.NewSource(7)).Perm(len(keys)) {
				require.NoError(t, db.Set(keys[i], []byte{byte(i)}))
			}

			itr, err := db.Iterator(nil, nil)
			require.NoError(t, err)
			require.Equal(t, keys, collectKeys(t, itr))

			ritr, err := db.ReverseIterator(nil, nil)
			require.NoError(t, err)
			reversed := make([][]byte, 0, len(keys))
			for i := len(keys) - 1; i >= 0; i-- {
				reversed = append(reversed, keys[i])
			}
			require.Equal(t, reversed, collectKeys(t, ritr))

			// The end bound is exclusive and compares in byte order too.
			itr, err = db.Iterator([]byte("a"), []byte("a\x01"))
			require.NoError(t, err)
			require.Equal(t, [][]byte{[]byte("a"), []byte("a\x00"), []byte("a\x00\x00")}, collectKeys(t, itr))

			ritr, err = db.ReverseIterator([]byte("a\x00"), []byte("ab"))
			require.NoError(t, err)
			require.Equal(t, [][]byte{[]byte("a\x01"), []byte("a\x00\x00"), []byte("a\x00")}, collectKeys(t, ritr))
		})
	}
}

// checkModelRanges compares full and random-range iteration, both directions,
// with the model.
func checkModelRanges(t *testing.T, db DB, model map[string][]byte, rng *rand.Rand) {
	t.Helper()

	ranges := [][2][]byte{{nil, nil}}
	for i := 0; i < 5; i++ {
		start, end := modelKey(rng), modelKey(rng)
		ranges = append(ranges, [2][]byte{start, end}, [2][]byte{nil, end}, [2][]byte{start, nil})
	}

	for _, r := range ranges {
		want := modelRange(model, r[0], r[1])

		itr, err := db.Iterator(r[0], r[1])
		require.NoError(t, err)
		require.Equal(t, want, collectPairs(t, itr), "Iterator(%x, %x)", r[0], r[1])

		for i, j := 0, len(want)-1; i < j; i, j = i+1, j-1 {
			want[i], want[j] = want[j], want[i]
		}
		ritr, err := db.ReverseIterator(r[0], r[1])
		require.NoError(t, err)
		require.Equal(t, want, collectPairs(t, ritr), "ReverseIterator(%x, %x)", r[0], r[1])
	}
}

// modelRange returns the model's pairs in [start, end), sorted by key. A nil
// bound is open.
func modelRange(model map[string][]byte, start, end []byte) [][2][]byte {
	pairs := [][2][]byte{}
	for k, v := range model {
		key := []byte(k)
		if start != nil && bytes.Compare(key, start) < 0 {
			continue
		}
		if end != nil && bytes.Compare(key, end) >= 0 {
			continue
		}
		pairs = append(pairs, [2][]byte{key, v})
	}
	sort.Slice(pairs, func(i, j int) bool { return bytes.Compare(pairs[i][0], pairs[j][0]) < 0 })
	return pairs
}

func collectPairs(t *testing.T, itr Iterator) [][2][]byte {
	t.Helper()
	defer itr.Close()
	pairs := [][2][]byte{}
	for ; itr.Valid(); itr.Next() {
		pairs = append(pairs, [2][]byte{
			append([]byte{}, itr.Key()...),
			append([]byte{}, itr.Value()...),
		})
	}
	require.NoError(t, itr.Error())
	return pairs
}

func collectKeys(t *testing.T, itr Iterator) [][]byte {
	t.Helper()
	keys := [][]byte{}
	for _, p := range collectPairs(t, itr) {
		keys = append(keys, p[0])
	}
	return keys
}

// modelKey returns a short random key from a small alphabet, so keys often
// share prefixes and collide with earlier keys.
func modelKey(rng *rand.Rand) []byte {
	alphabet := []byte{0x00, 0x01, 'a', 'b', 0xfe, 0xff}
	key := make([]byte, 1+rng.Intn(4))
	for i := range key {
		key[i] = alphabet[rng.Intn(len(alphabet))]
	}
	return key
}

// modelValue returns a random value. It can be empty but is never nil.
func modelValue(rng *rand.Rand) []byte {
	value := make([]byte, rng.Intn(4))
	rng.Read(value)
	return value
}
