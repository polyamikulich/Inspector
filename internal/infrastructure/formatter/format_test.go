package formatter

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

func TestFormat_TEXT_ReturnsTextOutput(t *testing.T) {
	t.Parallel()

	info := &domain.Info{
		Class:      "testdata.Dog",
		SuperClass: "Animal",
		Fields: []domain.Field{
			{Name: "Animal", Type: "Animal"},
			{Name: "Breed", Type: "string"},
		},
		Methods: []domain.Method{
			{Name: "Bark", Params: nil, ReturnType: "string"},
		},
		Hierarchy: domain.Hierarchy{
			"Dog": {
				"Animal": {},
			},
		},
	}

	out, err := Format(info, "TEXT")
	require.NoError(t, err)

	require.Contains(t, out, "Class: Dog\n")
	require.Contains(t, out, "Embeds: Animal\n")
	require.Contains(t, out, "Fields:\n")
	require.Contains(t, out, "Methods:\n")
	require.Contains(t, out, "Hierarchy:\n")

	// TEXT output should be non-empty and end with newline
	require.NotEmpty(t, out)
	require.True(t, strings.HasSuffix(out, "\n"))
}

func TestFormat_TEXT_IsCaseInsensitiveAndTrimsSpaces(t *testing.T) {
	t.Parallel()

	info := &domain.Info{
		Class:     "X",
		Fields:    nil,
		Methods:   nil,
		Hierarchy: nil,
	}

	out1, err := Format(info, " text ")
	require.NoError(t, err)

	out2, err := Format(info, "TEXT")
	require.NoError(t, err)

	require.Equal(t, out2, out1)
}

func TestFormat_JSON_ReturnsPrettyJSONAndRoundTrips(t *testing.T) {
	t.Parallel()

	info := &domain.Info{
		Class:      "testdata.Manager",
		Package:    "testdata",
		SuperClass: "Employee",
		Interfaces: []string{"Speaker"},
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

	out, err := Format(info, "JSON")
	require.NoError(t, err)
	require.NotEmpty(t, out)

	// Must end with newline (as implemented)
	require.True(t, strings.HasSuffix(out, "\n"))

	// It should be pretty JSON (indentation). We check a minimal hint.
	require.Contains(t, out, "\n  \"class\":")
	require.Contains(t, out, "\n  \"fields\":")
	require.Contains(t, out, "\n  \"methods\":")

	// Round-trip check
	var got domain.Info
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Equal(t, *info, got)
}

func TestFormat_JSON_IsCaseInsensitiveAndTrimsSpaces(t *testing.T) {
	t.Parallel()

	info := &domain.Info{Class: "X"}

	out1, err := Format(info, " json ")
	require.NoError(t, err)

	out2, err := Format(info, "JSON")
	require.NoError(t, err)

	require.Equal(t, out2, out1)
}

func TestFormat_UnsupportedFormat_ReturnsError(t *testing.T) {
	t.Parallel()

	info := &domain.Info{Class: "X"}

	out, err := Format(info, "XML")
	require.Error(t, err)
	require.Empty(t, out)
	require.Contains(t, err.Error(), "unsupported format")
	require.Contains(t, err.Error(), "XML")
}
