package cli

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/application"
)

func TestCLI_RequiresPackage(t *testing.T) {
	t.Parallel()

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"-s", "Dog", "-f", "TEXT"})

	err := cmd.Execute()
	require.Error(t, err)

	var ue *application.UsageError
	require.ErrorAs(t, err, &ue)
	require.Contains(t, err.Error(), "package is required")
}

func TestCLI_RequiresStruct(t *testing.T) {
	t.Parallel()

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"-p", "../../testdata", "-f", "TEXT"})

	err := cmd.Execute()
	require.Error(t, err)

	var ue *application.UsageError
	require.ErrorAs(t, err, &ue)
	require.Contains(t, err.Error(), "struct is required")
}

func TestCLI_DefaultFormatIsJSON(t *testing.T) {
	t.Parallel()

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"-p", "../../testdata", "-s", "Dog"})

	err := cmd.Execute()
	require.NoError(t, err)

	cfg, err := GetConfig()
	require.NoError(t, err)
	require.Equal(t, "JSON", cfg.Format)
}

func TestCLI_FormatIsCaseInsensitive_ValidatedToUpper(t *testing.T) {
	t.Parallel()

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"-p", "../../testdata", "-s", "Dog", "-f", "text"})

	err := cmd.Execute()
	require.NoError(t, err)

	cfg, err := GetConfig()
	require.NoError(t, err)
	require.Equal(t, "TEXT", cfg.Format)
}

func TestCLI_RejectsUnsupportedFormat(t *testing.T) {
	t.Parallel()

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"-p", "../../testdata", "-s", "Dog", "-f", "XML"})

	err := cmd.Execute()
	require.Error(t, err)

	var ue *application.UsageError
	require.ErrorAs(t, err, &ue)
	require.Contains(t, err.Error(), "format")
	require.Contains(t, err.Error(), "not supported")
}

func TestCLI_RejectsNonexistentPackagePath(t *testing.T) {
	t.Parallel()

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"-p", "./definitely_not_exists_12345", "-s", "Dog", "-f", "JSON"})

	err := cmd.Execute()
	require.Error(t, err)

	var ue *application.UsageError
	require.ErrorAs(t, err, &ue)
	require.Contains(t, err.Error(), "does not exist")
}

func TestCLI_RejectsMissingStructInPackage(t *testing.T) {
	t.Parallel()

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"-p", "../../testdata", "-s", "NoSuchStruct", "-f", "JSON"})

	err := cmd.Execute()
	require.Error(t, err)

	var ue *application.UsageError
	require.ErrorAs(t, err, &ue)
	require.Contains(t, err.Error(), "not found")
}
