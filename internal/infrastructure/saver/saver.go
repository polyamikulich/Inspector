package saver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/application"
)

func WriteInspectionResult(structName, format, out string) error {
	format = strings.ToUpper(strings.TrimSpace(format))

	filename, err := outputFilename(structName, format)
	if err != nil {
		return err
	}

	if err := os.WriteFile(filename, []byte(out), 0o644); err != nil {
		return fmt.Errorf("failed to write output file %q: %w", filename, err)
	}
	return nil
}

func outputFilename(structName, format string) (string, error) {
	var ext string
	switch format {
	case "TEXT":
		ext = ".txt"
	case "JSON":
		ext = ".json"
	default:
		return "", application.NewUsageError(fmt.Sprintf("unsupported format: %s", format))
	}
	return filepath.Base(structName) + ext, nil
}
