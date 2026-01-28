package create

import (
	"math/rand"
	"reflect"
	"time"
)

func Create[T any]() T {
	var zero T
	t := reflect.TypeOf(zero)
	if t == nil {
		return zero
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	v := createValue(t, r, 0, 4)
	return v.Interface().(T)
}

func createValue(t reflect.Type, r *rand.Rand, depth, maxDepth int) reflect.Value {
	if depth > maxDepth {
		return reflect.Zero(t)
	}

	// time.Time
	if t.PkgPath() == "time" && t.Name() == "Time" {
		sec := r.Int63n(20 * 365 * 24 * 3600)
		return reflect.ValueOf(time.Unix(sec, 0).UTC())
	}

	switch t.Kind() {
	case reflect.Bool:
		return reflect.ValueOf(r.Intn(2) == 0).Convert(t)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return reflect.ValueOf(int64(r.Intn(10_000))).Convert(t)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return reflect.ValueOf(uint64(r.Intn(10_000))).Convert(t)
	case reflect.Float32, reflect.Float64:
		return reflect.ValueOf(r.Float64() * 10_000).Convert(t)
	case reflect.String:
		return reflect.ValueOf(randString(r, 8+r.Intn(8))).Convert(t)

	case reflect.Pointer:
		elem := createValue(t.Elem(), r, depth+1, maxDepth)
		p := reflect.New(t.Elem())
		p.Elem().Set(elem)
		return p

	case reflect.Struct:
		v := reflect.New(t).Elem()
		for i := 0; i < t.NumField(); i++ {
			sf := t.Field(i)
			// только публичные
			if sf.PkgPath != "" {
				continue
			}
			fv := v.Field(i)
			if fv.CanSet() {
				fv.Set(createValue(sf.Type, r, depth+1, maxDepth))
			}
		}
		return v

	case reflect.Slice:
		n := r.Intn(4)
		s := reflect.MakeSlice(t, n, n)
		for i := 0; i < n; i++ {
			s.Index(i).Set(createValue(t.Elem(), r, depth+1, maxDepth))
		}
		return s

	case reflect.Array:
		a := reflect.New(t).Elem()
		for i := 0; i < t.Len(); i++ {
			a.Index(i).Set(createValue(t.Elem(), r, depth+1, maxDepth))
		}
		return a

	case reflect.Map:
		n := r.Intn(4)
		m := reflect.MakeMapWithSize(t, n)
		for i := 0; i < n; i++ {
			k := createValue(t.Key(), r, depth+1, maxDepth)
			v := createValue(t.Elem(), r, depth+1, maxDepth)
			m.SetMapIndex(k, v)
		}
		return m

	default:
		return reflect.Zero(t)
	}
}

func randString(r *rand.Rand, n int) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[r.Intn(len(alphabet))]
	}
	return string(b)
}
