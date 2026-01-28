package formatter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

func Format(info *domain.Info, format string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(format)) {
	case "TEXT":
		return NewTextFormatter().FormatToStringStrict(info), nil
	case "JSON":
		b, err := NewJSONFormatter().Format(info)
		if err != nil {
			return "", err
		}
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, b, "", "  "); err == nil {
			return pretty.String() + "\n", nil
		}
		return string(b) + "\n", nil
	default:
		return "", fmt.Errorf("unsupported format: %s", format)
	}
}
