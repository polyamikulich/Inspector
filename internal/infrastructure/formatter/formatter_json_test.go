package formatter

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

func TestJSONFormatter_Format_BasicStructure(t *testing.T) {
	t.Parallel()

	f := NewJSONFormatter()

	info := &domain.Info{
		Class:      "testdata.Person",
		Package:    "testdata",
		SuperClass: "Human",
		Interfaces: []string{"Serializable"},
		Fields: []domain.Field{
			{Name: "name", Type: "string"},
			{Name: "age", Type: "int"},
		},
		Methods: []domain.Method{
			{Name: "Name", Params: []string{}, ReturnType: "string"},
			{Name: "SetAge", Params: []string{"int"}},
		},
		Hierarchy: domain.Hierarchy{
			"Manager": {
				"Employee": {
					"Person": {
						"Human": {},
					},
				},
			},
		},
	}

	b, err := f.Format(info)
	require.NoError(t, err)
	require.NotEmpty(t, b)

	var got domain.Info
	require.NoError(t, json.Unmarshal(b, &got))

	require.Equal(t, info.Class, got.Class)
	require.Equal(t, info.Package, got.Package)
	require.Equal(t, info.SuperClass, got.SuperClass)
	require.Equal(t, info.Interfaces, got.Interfaces)
	require.Equal(t, info.Fields, got.Fields)
	require.Equal(t, info.Methods, got.Methods)
	require.Equal(t, info.Hierarchy, got.Hierarchy)
}

func TestJSONFormatter_Format_OmitsEmptyReturnType(t *testing.T) {
	t.Parallel()

	f := NewJSONFormatter()

	info := &domain.Info{
		Class: "testdata.Person",
		Methods: []domain.Method{
			{Name: "SetAge", Params: []string{"int"}, ReturnType: ""},
		},
		Hierarchy: domain.Hierarchy{"Person": {}},
	}

	b, err := f.Format(info)
	require.NoError(t, err)

	// returnType has `omitempty`, so it should be absent when empty.
	require.NotContains(t, string(b), `"returnType"`)
}

func TestJSONFormatter_Format_DogExampleRoundTrip(t *testing.T) {
	t.Parallel()

	f := NewJSONFormatter()

	info := &domain.Info{
		Class:      "testdata.Dog",
		Package:    "testdata",
		SuperClass: "Animal",
		Interfaces: []string{"Speaker", "Runner"},
		Fields: []domain.Field{
			{Name: "Animal", Type: "Animal"},
			{Name: "Breed", Type: "string"},
		},
		Methods: []domain.Method{
			{Name: "Bark", Params: nil, ReturnType: "string"},
			{Name: "Run", Params: nil, ReturnType: "string"},
			{Name: "Speak", Params: nil, ReturnType: "string"},
		},
		Hierarchy: domain.Hierarchy{
			"Dog": {
				"Animal": {},
			},
		},
	}

	b, err := f.Format(info)
	require.NoError(t, err)

	var got domain.Info
	require.NoError(t, json.Unmarshal(b, &got))
	require.Equal(t, info, &got)
}

func TestJSONFormatter_Format_ManagerHierarchyChainRoundTrip(t *testing.T) {
	t.Parallel()

	f := NewJSONFormatter()

	info := &domain.Info{
		Class:      "testdata.Manager",
		Package:    "testdata",
		SuperClass: "Employee",
		Fields: []domain.Field{
			{Name: "Employee", Type: "Employee"},
			{Name: "TeamSize", Type: "int"},
			{Name: "Budget", Type: "float64"},
		},
		Methods: []domain.Method{
			{Name: "IncreaseBudget", Params: []string{"float64"}, ReturnType: ""},
			{Name: "GetTeamInfo", Params: nil, ReturnType: "(int, []string)"},
		},
		Hierarchy: domain.Hierarchy{
			"Manager": {
				"Employee": {
					"Person": {
						"Human": {},
					},
				},
			},
		},
	}

	b, err := f.Format(info)
	require.NoError(t, err)

	var got domain.Info
	require.NoError(t, json.Unmarshal(b, &got))

	// Verify a few key fields and the hierarchy structure.
	require.Equal(t, "testdata.Manager", got.Class)
	require.Equal(t, "Employee", got.SuperClass)
	require.Equal(t, info.Hierarchy, got.Hierarchy)
}
