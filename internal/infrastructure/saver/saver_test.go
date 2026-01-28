package saver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/application"
)

func TestWriteInspectionResult_WritesTXTFile(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	prevWd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(tmp))
	t.Cleanup(func() { _ = os.Chdir(prevWd) })

	const (
		structName = "Dog"
		format     = "TEXT"
		content    = "hello text\n"
	)

	err = WriteInspectionResult(structName, format, content)
	require.NoError(t, err)

	path := filepath.Join(tmp, "Dog.txt")
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, content, string(b))
}

func TestWriteInspectionResult_WritesJSONFile_CaseAndSpaces(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	prevWd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(tmp))
	t.Cleanup(func() { _ = os.Chdir(prevWd) })

	const (
		structName = "Manager"
		format     = "  json  "
		content    = "{\n  \"ok\": true\n}\n"
	)

	err = WriteInspectionResult(structName, format, content)
	require.NoError(t, err)

	path := filepath.Join(tmp, "Manager.json")
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, content, string(b))
}

func TestWriteInspectionResult_UsesFilepathBaseForStructName(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	prevWd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(tmp))
	t.Cleanup(func() { _ = os.Chdir(prevWd) })

	structName := "../../Evil"
	err = WriteInspectionResult(structName, "TEXT", "x")
	require.NoError(t, err)

	// Must exist in tmp with sanitized name
	_, err = os.Stat(filepath.Join(tmp, "Evil.txt"))
	require.NoError(t, err)
	_, err = os.Stat(filepath.Join(tmp, "..", "..", "Evil.txt"))
	require.Error(t, err)
}

func TestWriteInspectionResult_UnsupportedFormat_ReturnsUsageError(t *testing.T) {
	t.Parallel()

	err := WriteInspectionResult("Dog", "XML", "x")
	require.Error(t, err)

	var ue *application.UsageError
	require.ErrorAs(t, err, &ue)
	require.Contains(t, err.Error(), "unsupported format")
	require.Contains(t, err.Error(), "XML")
}
