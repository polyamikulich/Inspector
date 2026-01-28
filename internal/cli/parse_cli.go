package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

func parseConfig(cmd *cobra.Command, _ []string) (*domain.Config, error) {
	p, _ := cmd.Flags().GetString("package")
	if strings.TrimSpace(p) == "" {
		return nil, application.NewUsageError("package is required (-p, --package)")
	}

	s, _ := cmd.Flags().GetString("struct")
	if strings.TrimSpace(s) == "" {
		return nil, application.NewUsageError("struct is required (-s, --struct)")
	}

	f, _ := cmd.Flags().GetString("format")
	if strings.TrimSpace(f) == "" {
		f = "JSON"
	}

	return &domain.Config{Package: p, Struct: s, Format: f}, nil
}
