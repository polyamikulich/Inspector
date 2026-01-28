package inspector

import (
	"go/ast"
	"go/token"
	"sort"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

// Иерархия как цепочка embedded вверх.
func (i *Inspector) buildEmbedHierarchy(structName string) domain.Hierarchy {
	root := make(domain.Hierarchy)
	curName := structName
	curNode := root
	seen := map[string]bool{}

	for depth := 0; depth < 20; depth++ {
		if seen[curName] {
			break
		}
		seen[curName] = true

		next := make(domain.Hierarchy)
		curNode[curName] = next
		curNode = next

		st, _, found := i.findStruct(curName)
		if !found || st == nil {
			break
		}
		super := firstEmbedName(st, i.fset)
		if super == "" {
			break
		}
		curName = super
	}

	return root
}

type funcSig struct {
	params  []string
	results []string
}

// Реализуемые интерфейсы пакета - по совпадению сигнатур.
func (i *Inspector) findImplementedInterfaces(typeSpec *ast.TypeSpec) []string {
	if typeSpec == nil || typeSpec.Name == nil {
		return nil
	}
	typeName := typeSpec.Name.Name

	valueSet := map[string]funcSig{}
	ptrSet := map[string]funcSig{}

	for _, f := range i.pkg.Files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Name == nil {
				continue
			}
			base := receiverBaseIdent(fd.Recv.List[0].Type)
			if base != typeName {
				continue
			}
			sig := funcSig{
				params:  fieldListTypes(fd.Type.Params, i.fset),
				results: fieldListTypes(fd.Type.Results, i.fset),
			}
			_, isPtr := fd.Recv.List[0].Type.(*ast.StarExpr)
			if isPtr {
				ptrSet[fd.Name.Name] = sig
			} else {
				valueSet[fd.Name.Name] = sig
			}
		}
	}

	// *T includes both
	mergedPtr := map[string]funcSig{}
	for k, v := range valueSet {
		mergedPtr[k] = v
	}
	for k, v := range ptrSet {
		mergedPtr[k] = v
	}

	var impl []string
	for _, f := range i.pkg.Files {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || ts.Name == nil {
					continue
				}
				it, ok := ts.Type.(*ast.InterfaceType)
				if !ok {
					continue
				}
				if interfaceSatisfied(it, mergedPtr, i.fset) {
					impl = append(impl, ts.Name.Name)
				}
			}
		}
	}

	sort.Strings(impl)
	return impl
}

func interfaceSatisfied(it *ast.InterfaceType, have map[string]funcSig, fset *token.FileSet) bool {
	if it.Methods == nil {
		return true
	}

	for _, m := range it.Methods.List {
		// embedded interfaces не поддерживаем в этой версии (чтобы не врать).
		if len(m.Names) == 0 {
			return false
		}
		name := m.Names[0].Name
		ft, ok := m.Type.(*ast.FuncType)
		if !ok {
			return false
		}
		want := funcSig{
			params:  fieldListTypes(ft.Params, fset),
			results: fieldListTypes(ft.Results, fset),
		}

		got, ok := have[name]
		if !ok || !sameSig(want, got) {
			return false
		}
	}

	return true
}

func sameSig(a, b funcSig) bool {
	if len(a.params) != len(b.params) || len(a.results) != len(b.results) {
		return false
	}
	for i := range a.params {
		if a.params[i] != b.params[i] {
			return false
		}
	}
	for i := range a.results {
		if a.results[i] != b.results[i] {
			return false
		}
	}
	return true
}
