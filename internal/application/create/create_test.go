package create

import (
	"math/rand"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// локальные типы для тестов

type nested struct {
	X int
}

type sample struct {
	S     string
	N     int
	B     bool
	T     time.Time
	Arr   [3]int
	Slice []string
	Map   map[string]int
	Ptr   *nested

	private string // должен остаться нулевым
}

type node struct {
	Next *node
	V    int
}

func TestCreate_FillsPublicFields_AndLeavesPrivateZero(t *testing.T) {
	t.Parallel()

	v := Create[sample]()

	// Public fields should be set (not necessarily all non-zero, but likely).
	require.NotEmpty(t, v.S)
	require.NotEqual(t, time.Time{}, v.T)

	// Private field must remain zero value (empty string)
	require.Equal(t, "", v.private)

	require.Len(t, v.Arr, 3)

	// Ptr should be non-nil (pointer branch always allocates)
	require.NotNil(t, v.Ptr)
}

func TestCreate_GeneratesTimeTimeNonZero(t *testing.T) {
	t.Parallel()

	type hasTime struct {
		When time.Time
	}
	v := Create[hasTime]()

	require.NotEqual(t, time.Time{}, v.When)
}

func TestCreate_GeneratesSlicesAndMaps_WithValidElementTypes(t *testing.T) {
	t.Parallel()

	// Run multiple times to reduce chance of getting always length 0.
	type hasCollections struct {
		SS []string
		MM map[string]int
	}

	seenNonEmptySlice := false
	seenNonEmptyMap := false

	for i := 0; i < 30; i++ {
		v := Create[hasCollections]()

		// slice is always non-nil (MakeSlice with len n; for n=0 it is non-nil)
		require.NotNil(t, v.SS)

		// map is always non-nil
		require.NotNil(t, v.MM)

		if len(v.SS) > 0 {
			seenNonEmptySlice = true
			require.IsType(t, "", v.SS[0])
		}
		if len(v.MM) > 0 {
			seenNonEmptyMap = true
			for k, val := range v.MM {
				require.NotEmpty(t, k)
				require.IsType(t, 0, val)
				break
			}
		}

		if seenNonEmptySlice && seenNonEmptyMap {
			break
		}
	}

	require.True(t, seenNonEmptySlice, "expected to see a non-empty slice at least once")
	require.True(t, seenNonEmptyMap, "expected to see a non-empty map at least once")
}

func TestCreate_HandlesRecursiveTypes_WithoutInfiniteRecursion(t *testing.T) {
	t.Parallel()

	v := Create[node]()

	// Must terminate, and produce a valid value.
	require.NotZero(t, v.V)

	cur := &v
	steps := 0
	for cur != nil {
		steps++
		if steps > 20 {
			t.Fatalf("expected recursion to stop, but chain too long: %d", steps)
		}
		cur = cur.Next
	}
}

func TestCreate_NilTypeParameter_ReturnsZero(t *testing.T) {
	t.Parallel()

	// When T is an interface and zero is nil, reflect.TypeOf(zero) == nil.
	var v any = Create[any]()
	require.Nil(t, v)
}

func TestRandString_LengthAndAlphabet(t *testing.T) {
	t.Parallel()

	// We test randString indirectly by calling createValue on string type with a deterministic rand.
	r := rand.New(rand.NewSource(1))
	v := createValue(reflect.TypeOf(""), r, 0, 4).String()

	require.GreaterOrEqual(t, len(v), 8)
	require.LessOrEqual(t, len(v), 15)

	for _, ch := range v {
		require.True(t,
			(ch >= 'a' && ch <= 'z') ||
				(ch >= 'A' && ch <= 'Z') ||
				(ch >= '0' && ch <= '9'),
			"unexpected char %q in %q", ch, v,
		)
	}
}
