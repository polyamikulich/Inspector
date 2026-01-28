package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

var cliConfig *domain.Config

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "inspector -p <package_dir> -s <StructName> [-f TEXT|JSON]",
		Short:        "Go struct inspector utility",
		Long:         "Analyzes a struct in a Go package and prints info in TEXT or JSON format.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := parseConfig(cmd, args)
			if err != nil {
				return err
			}
			if err := validateConfig(cfg); err != nil {
				return err
			}
			cliConfig = cfg
			return nil
		},
	}

	cmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		printMainHelp(cmd)
	})

	cmd.Flags().StringP("package", "p", "", "Path to directory with Go package (required)")
	cmd.Flags().StringP("struct", "s", "", "Struct name (required)")
	cmd.Flags().StringP("format", "f", "JSON", "Output format: TEXT or JSON")

	return cmd
}

func GetConfig() (*domain.Config, error) {
	if cliConfig == nil {
		return nil, fmt.Errorf("configuration not loaded")
	}
	return cliConfig, nil
}

func printMainHelp(cmd *cobra.Command) {
	fmt.Print("Usage: inspector -p <package_dir> -s <StructName> [-f TEXT|JSON]\n")
	fmt.Printf("%s\n\n", cmd.Long)
	fmt.Print("Options:\n")

	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		if flag.Hidden {
			return
		}
		if flag.Shorthand != "" {
			fmt.Printf("  -%s, --%s\t%s", flag.Shorthand, flag.Name, flag.Usage)
		} else {
			fmt.Printf("      --%s\t%s", flag.Name, flag.Usage)
		}
		if flag.DefValue != "" && flag.DefValue != "false" {
			fmt.Printf(" (default %q)", flag.DefValue)
		}
		fmt.Print("\n")
	})
}
