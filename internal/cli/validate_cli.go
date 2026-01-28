package cli

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

func validateConfig(cfg *domain.Config) error {
	if err := validatePackage(cfg); err != nil {
		return application.NewUsageError(err.Error())
	}
	if err := validateStruct(cfg); err != nil {
		return application.NewUsageError(err.Error())
	}
	if err := validateFormat(cfg); err != nil {
		return application.NewUsageError(err.Error())
	}
	return nil
}

func validatePackage(cfg *domain.Config) error {
	absPath, err := filepath.Abs(cfg.Package)
	if err != nil {
		return fmt.Errorf("invalid package path %q: %w", cfg.Package, err)
	}
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("package path %q does not exist", cfg.Package)
	}
	return nil
}

func validateStruct(cfg *domain.Config) error {
	absPath, _ := filepath.Abs(cfg.Package)

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, absPath, nil, 0)
	if err != nil {
		return fmt.Errorf("failed to parse package %q: %w", cfg.Package, err)
	}
	if len(pkgs) == 0 {
		return fmt.Errorf("no Go package found in %q", cfg.Package)
	}

	var pkg *ast.Package
	for _, p := range pkgs {
		pkg = p
		break
	}

	found := false
	for _, file := range pkg.Files {
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}
			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || typeSpec.Name.Name != cfg.Struct {
					continue
				}
				if _, ok := typeSpec.Type.(*ast.StructType); ok {
					found = true
					break
				}
				return fmt.Errorf("type %q exists but is not a struct", cfg.Struct)
			}
			if found {
				break
			}
		}
		if found {
			break
		}
	}

	if !found {
		return fmt.Errorf("struct %q not found in package %q", cfg.Struct, cfg.Package)
	}
	return nil
}

func validateFormat(cfg *domain.Config) error {
	f := strings.ToUpper(strings.TrimSpace(cfg.Format))
	switch f {
	case "JSON", "TEXT":
		cfg.Format = f
		return nil
	default:
		return fmt.Errorf("format %q is not supported (use TEXT or JSON)", cfg.Format)
	}
}
