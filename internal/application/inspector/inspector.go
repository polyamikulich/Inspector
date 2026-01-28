package inspector

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

type Inspector struct {
	pkgDir string
	pkg    *ast.Package
	fset   *token.FileSet
}

func NewInspector(pkgDir string) (*Inspector, error) {
	abs, err := filepath.Abs(pkgDir)
	if err != nil {
		return nil, fmt.Errorf("invalid package path %q: %w", pkgDir, err)
	}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, abs, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse package %q: %w", abs, err)
	}
	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no Go package found in %q", abs)
	}

	var pkg *ast.Package
	for _, p := range pkgs {
		pkg = p
		break
	}

	return &Inspector{pkgDir: abs, pkg: pkg, fset: fset}, nil
}

func (i *Inspector) InspectStruct(structName string) (*domain.Info, error) {
	st, typeSpec, found := i.findStruct(structName)
	if !found {
		return nil, fmt.Errorf("struct %q not found in package %q", structName, i.pkg.Name)
	}
	if st == nil {
		return nil, fmt.Errorf("type %q exists but is not a struct", structName)
	}

	return &domain.Info{
		Class:      i.pkg.Name + "." + structName,
		Package:    i.pkg.Name,
		SuperClass: firstEmbedName(st, i.fset),
		Fields:     extractFields(st, i.fset),
		Methods:    i.extractMethodsForType(typeSpec),
		Interfaces: i.findImplementedInterfaces(typeSpec),
		Hierarchy:  i.buildEmbedHierarchy(structName),
	}, nil
}

func (i *Inspector) findStruct(structName string) (*ast.StructType, *ast.TypeSpec, bool) {
	for _, f := range i.pkg.Files {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || ts.Name == nil || ts.Name.Name != structName {
					continue
				}
				st, _ := ts.Type.(*ast.StructType)
				return st, ts, true
			}
		}
	}
	return nil, nil, false
}
