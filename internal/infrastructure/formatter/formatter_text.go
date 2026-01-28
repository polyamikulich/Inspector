package formatter

import (
	"fmt"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

type TextFormatter struct{}

func NewTextFormatter() *TextFormatter { return &TextFormatter{} }

// Строго по секциям из README: Class, Embeds, Fields, Methods, Hierarchy.
func (f *TextFormatter) FormatToStringStrict(info *domain.Info) string {
	var sb strings.Builder

	class := info.Class
	if idx := strings.LastIndex(class, "."); idx >= 0 {
		class = class[idx+1:]
	}

	sb.WriteString(fmt.Sprintf("Class: %s\n", class))

	if info.SuperClass != "" {
		sb.WriteString(fmt.Sprintf("Embeds: %s\n", info.SuperClass))
	}

	sb.WriteString("Fields:\n")
	for _, field := range info.Fields {
		sb.WriteString(fmt.Sprintf("  - %s (%s)\n", field.Name, strings.TrimSpace(field.Type)))
	}

	sb.WriteString("Methods:\n")
	for _, m := range info.Methods {
		ret := ""
		if m.ReturnType != "" {
			ret = fmt.Sprintf(" : %s", strings.TrimSpace(m.ReturnType))
		}
		sb.WriteString(fmt.Sprintf("  - %s(%s)%s\n", m.Name, strings.Join(m.Params, ", "), ret))
	}

	sb.WriteString("Hierarchy:\n")
	printHierarchy(&sb, info.Hierarchy, 0)

	return sb.String()
}

func printHierarchy(sb *strings.Builder, h domain.Hierarchy, depth int) {
	for name, sub := range h {
		if depth == 0 {
			sb.WriteString(fmt.Sprintf("%s\n", name))
		} else {
			indent := strings.Repeat("  ", depth-1)
			sb.WriteString(fmt.Sprintf("%s└── %s\n", indent, name))
		}
		printHierarchy(sb, sub, depth+1)
	}
}
