package inspector

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"sort"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

func extractFields(st *ast.StructType, fset *token.FileSet) []domain.Field {
	var out []domain.Field
	if st.Fields == nil {
		return out
	}

	for _, f := range st.Fields.List {
		typ := exprString(f.Type, fset)
		tag := ""
		if f.Tag != nil {
			tag = strings.Trim(f.Tag.Value, "`")
		}

		if len(f.Names) == 0 {
			// embedded field
			name := strings.TrimPrefix(typ, "*")
			out = append(out, domain.Field{
				Name:       name,
				Type:       typ,
				Tag:        tag,
				IsEmbedded: true,
			})
			continue
		}

		for _, n := range f.Names {
			if n == nil {
				continue
			}
			out = append(out, domain.Field{
				Name: n.Name,
				Type: typ,
				Tag:  tag,
			})
		}
	}

	return out
}

func firstEmbedName(st *ast.StructType, fset *token.FileSet) string {
	if st.Fields == nil {
		return ""
	}
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 && f.Type != nil {
			t := exprString(f.Type, fset)
			return strings.TrimPrefix(t, "*")
		}
	}
	return ""
}

// Методы через AST: включаем и экспортируемые, и неэкспортируемые.
func (i *Inspector) extractMethodsForType(typeSpec *ast.TypeSpec) []domain.Method {
	if typeSpec == nil || typeSpec.Name == nil {
		return nil
	}
	typeName := typeSpec.Name.Name

	var methods []domain.Method
	for _, f := range i.pkg.Files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Name == nil {
				continue
			}
			recvTypeName := receiverBaseIdent(fd.Recv.List[0].Type)
			if recvTypeName != typeName {
				continue
			}

			m := domain.Method{
				Name:   fd.Name.Name,
				Params: fieldListTypes(fd.Type.Params, i.fset),
			}
			rets := fieldListTypes(fd.Type.Results, i.fset)
			if len(rets) == 1 {
				m.ReturnType = rets[0]
			} else if len(rets) > 1 {
				m.ReturnType = "(" + strings.Join(rets, ", ") + ")"
			}
			methods = append(methods, m)
		}
	}

	sort.Slice(methods, func(a, b int) bool { return methods[a].Name < methods[b].Name })
	return methods
}

func receiverBaseIdent(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return receiverBaseIdent(t.X)
	case *ast.IndexExpr:
		return receiverBaseIdent(t.X)
	case *ast.IndexListExpr:
		return receiverBaseIdent(t.X)
	default:
		return ""
	}
}

func fieldListTypes(fl *ast.FieldList, fset *token.FileSet) []string {
	if fl == nil || len(fl.List) == 0 {
		return nil
	}
	var out []string
	for _, f := range fl.List {
		if f == nil || f.Type == nil {
			continue
		}
		t := exprString(f.Type, fset)
		count := len(f.Names)
		if count == 0 {
			count = 1
		}
		for k := 0; k < count; k++ {
			out = append(out, t)
		}
	}
	return out
}

func exprString(expr ast.Expr, fset *token.FileSet) string {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, expr); err != nil {
		return "unknown"
	}
	return buf.String()
}
