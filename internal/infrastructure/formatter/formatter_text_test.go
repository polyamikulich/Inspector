package formatter

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

func TestTextFormatter_FormatToStringStrict_BasicSectionsAndClassTrim(t *testing.T) {
	t.Parallel()

	f := NewTextFormatter()

	info := &domain.Info{
		Class:      "testdata.Person",
		SuperClass: "Human",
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

	out := f.FormatToStringStrict(info)

	require.Contains(t, out, "Class: Person\n")
	require.Contains(t, out, "Embeds: Human\n")

	require.Contains(t, out, "Fields:\n")
	require.Contains(t, out, "  - name (string)\n")
	require.Contains(t, out, "  - age (int)\n")

	require.Contains(t, out, "Methods:\n")
	require.Contains(t, out, "  - Name() : string\n")
	require.Contains(t, out, "  - SetAge(int)\n")

	require.Contains(t, out, "Hierarchy:\n")
	require.Contains(t, out, "Manager\n")
	require.Contains(t, out, "└── Employee\n")
	require.Contains(t, out, "  └── Person\n")

	// Доп. проверка: output не пустой и заканчивается переводом строки (опционально)
	require.NotEmpty(t, out)
	require.True(t, strings.HasSuffix(out, "\n"), "expected output to end with newline, got:\n%s", out)
}

func TestTextFormatter_FormatToStringStrict_EmbedsOmittedWhenEmpty(t *testing.T) {
	t.Parallel()

	f := NewTextFormatter()

	info := &domain.Info{
		Class: "Person",
		Fields: []domain.Field{
			{Name: "name", Type: "string"},
		},
		Methods:   []domain.Method{{Name: "Name", Params: nil, ReturnType: "string"}},
		Hierarchy: domain.Hierarchy{"Person": {}},
	}

	out := f.FormatToStringStrict(info)

	require.NotContains(t, out, "Embeds:")
	require.Contains(t, out, "Class: Person\n")
	require.Contains(t, out, "Fields:\n")
	require.Contains(t, out, "Methods:\n")
	require.Contains(t, out, "Hierarchy:\n")
}

func TestTextFormatter_FormatToStringStrict_TrimsWhitespaceInFieldTypesAndReturnTypes(t *testing.T) {
	t.Parallel()

	f := NewTextFormatter()
	info := &domain.Info{
		Class: "P",
		Fields: []domain.Field{
			{Name: "A", Type: "  int  "},
			{Name: "B", Type: "\t[]string\n"},
		},
		Methods: []domain.Method{
			{Name: "M", Params: []string{" int "}, ReturnType: "  string \n"},
		},
		Hierarchy: domain.Hierarchy{"P": {}},
	}

	out := f.FormatToStringStrict(info)

	require.Contains(t, out, "  - A (int)\n")
	require.Contains(t, out, "  - B ([]string)\n")
	require.Contains(t, out, "  - M( int ) : string\n") // Params are not TrimSpace'd in formatter; only ReturnType/Field.Type.
}

func TestTextFormatter_FormatToStringStrict_HandlesEmptyFieldsMethodsHierarchy(t *testing.T) {
	t.Parallel()

	f := NewTextFormatter()
	info := &domain.Info{
		Class:     "X",
		Fields:    nil,
		Methods:   nil,
		Hierarchy: nil,
	}

	out := f.FormatToStringStrict(info)

	// Even when empty, section headers should exist.
	require.Contains(t, out, "Class: X\n")
	require.Contains(t, out, "Fields:\n")
	require.Contains(t, out, "Methods:\n")
	require.Contains(t, out, "Hierarchy:\n")
	require.NotContains(t, out, "Embeds:")
}

func TestTextFormatter_FormatToStringStrict_DogOutputContainsExpectedSections(t *testing.T) {
	t.Parallel()

	f := NewTextFormatter()
	info := &domain.Info{
		Class:      "testdata.Dog",
		SuperClass: "Animal",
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

	out := f.FormatToStringStrict(info)

	require.Contains(t, out, "Class: Dog\n")
	require.Contains(t, out, "Embeds: Animal\n")

	require.Contains(t, out, "Fields:\n")
	require.Contains(t, out, "  - Animal (Animal)\n")
	require.Contains(t, out, "  - Breed (string)\n")

	require.Contains(t, out, "Methods:\n")
	require.Contains(t, out, "  - Bark() : string\n")
	require.Contains(t, out, "  - Run() : string\n")
	require.Contains(t, out, "  - Speak() : string\n")

	require.Contains(t, out, "Hierarchy:\n")
	require.Contains(t, out, "Dog\n")
	require.Contains(t, out, "└── Animal\n")
}

func TestTextFormatter_FormatToStringStrict_ManagerHierarchyChain(t *testing.T) {
	t.Parallel()

	f := NewTextFormatter()
	info := &domain.Info{
		Class:      "testdata.Manager",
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

	out := f.FormatToStringStrict(info)

	require.Contains(t, out, "Class: Manager\n")
	require.Contains(t, out, "Embeds: Employee\n")

	require.Contains(t, out, "Methods:\n")
	require.Contains(t, out, "  - IncreaseBudget(float64)\n")
	require.Contains(t, out, "  - GetTeamInfo() : (int, []string)\n")

	require.Contains(t, out, "Hierarchy:\n")
	require.Contains(t, out, "Manager\n")
	require.Contains(t, out, "└── Employee\n")
	require.Contains(t, out, "  └── Person\n")
	require.Contains(t, out, "    └── Human\n")
}

func TestTextFormatter_FormatToStringStrict_NoEmbedsLineForDogWhenSuperClassEmpty(t *testing.T) {
	t.Parallel()

	f := NewTextFormatter()
	info := &domain.Info{
		Class: "testdata.Dog",
		Fields: []domain.Field{
			{Name: "Breed", Type: "string"},
		},
		Methods: []domain.Method{
			{Name: "Bark", Params: nil, ReturnType: "string"},
		},
		Hierarchy: domain.Hierarchy{"Dog": {}},
	}

	out := f.FormatToStringStrict(info)

	require.Contains(t, out, "Class: Dog\n")
	require.NotContains(t, out, "Embeds:")
	require.Contains(t, out, "Fields:\n")
	require.Contains(t, out, "Methods:\n")
	require.Contains(t, out, "Hierarchy:\n")
}
