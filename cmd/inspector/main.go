package main

import (
	"errors"
	"fmt"
	"os"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/application/inspector"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/cli"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/infrastructure/formatter"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/infrastructure/saver"
)

func main() {
	rootCmd := cli.NewRootCommand()
	if err := rootCmd.Execute(); err != nil {
		os.Exit(exitCode(err))
	}

	cfg, err := cli.GetConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ins, err := inspector.NewInspector(cfg.Package)
	if err != nil {
		printErr(err)
		os.Exit(1)
	}

	info, err := ins.InspectStruct(cfg.Struct)
	if err != nil {
		printErr(err)
		os.Exit(exitCode(err))
	}

	out, err := formatter.Format(info, cfg.Format)
	if err != nil {
		// По идее не должно случиться, т.к. формат валидируется в CLI,
		// но на всякий случай считаем это некорректным использованием.
		printErr(application.NewUsageError(err.Error()))
		os.Exit(2)
	}

	if err := saver.WriteInspectionResult(cfg.Struct, cfg.Format, out); err != nil {
		printErr(err)
		os.Exit(exitCode(err))
	}

	os.Exit(0)
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var ue *application.UsageError
	if errors.As(err, &ue) {
		return 2
	}
	return 1
}

func printErr(err error) {
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, err)
}
