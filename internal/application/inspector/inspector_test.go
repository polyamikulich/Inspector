package inspector

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/domain"
)

const testdataPath = "../../../testdata"

func TestNewInspector_Success(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)
	require.NotNil(t, ins)

	require.NotNil(t, ins.fset)
	require.NotNil(t, ins.pkg)
	require.NotEmpty(t, ins.pkg.Name)
}

func TestNewInspector_ErrorOnNonexistentDir(t *testing.T) {
	t.Parallel()

	_, err := NewInspector(filepath.Join(testdataPath, "definitely_not_exists_12345"))
	require.Error(t, err)
}

func TestNewInspector_ErrorOnEmptyDir(t *testing.T) {
	t.Parallel()

	empty := t.TempDir()

	_, err := NewInspector(empty)
	require.Error(t, err)
	require.Contains(t, err.Error(), "no Go package found")
}

func TestInspector_findStruct_FindsStructTypeSpec(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	st, ts, found := ins.findStruct("Dog")
	require.True(t, found)
	require.NotNil(t, st)
	require.NotNil(t, ts)
	require.Equal(t, "Dog", ts.Name.Name)
}

func TestInspector_findStruct_NotFound(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	st, ts, found := ins.findStruct("NoSuchStruct")
	require.False(t, found)
	require.Nil(t, st)
	require.Nil(t, ts)
}

func TestInspector_InspectStruct_ReturnsErrorWhenStructNotFound(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	_, err = ins.InspectStruct("NoSuchStruct")
	require.Error(t, err)
	require.Contains(t, err.Error(), "not found")
}

func TestInspector_InspectStruct_SetsClassAndPackage(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	info, err := ins.InspectStruct("Dog")
	require.NoError(t, err)
	require.NotNil(t, info)

	require.Contains(t, info.Class, ".Dog")
	require.NotEmpty(t, info.Package)
}

// -------Тесты для ast_extract.go-----------
func TestExtractFields_IncludesNamedAndEmbeddedAndTags(t *testing.T) {
	t.Parallel()

	src := `package p
type Base struct{}
type S struct {
	Base
	*Base
	Name string  ` + "`json:\"name\"`" + `
	Age  int     ` + "`db:\"age\"`" + `
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "s.go", src, parser.ParseComments)
	require.NoError(t, err)

	var st *ast.StructType
	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok || ts.Name == nil || ts.Name.Name != "S" {
			return true
		}
		s, ok := ts.Type.(*ast.StructType)
		require.True(t, ok)
		st = s
		return false
	})
	require.NotNil(t, st)

	fields := extractFields(st, fset)
	require.Len(t, fields, 4)

	// embedded Base
	require.Equal(t, "Base", fields[0].Name)
	require.Equal(t, "Base", fields[0].Type)
	require.True(t, fields[0].IsEmbedded)

	// embedded *Base (name should be "Base", type should keep "*Base")
	require.Equal(t, "Base", fields[1].Name)
	require.Equal(t, "*Base", fields[1].Type)
	require.True(t, fields[1].IsEmbedded)

	// named with tags
	require.Equal(t, "Name", fields[2].Name)
	require.Equal(t, "string", fields[2].Type)
	require.Equal(t, `json:"name"`, fields[2].Tag)
	require.False(t, fields[2].IsEmbedded)

	require.Equal(t, "Age", fields[3].Name)
	require.Equal(t, "int", fields[3].Type)
	require.Equal(t, `db:"age"`, fields[3].Tag)
	require.False(t, fields[3].IsEmbedded)
}

func TestFirstEmbedName_ReturnsFirstEmbeddedWithoutPointer(t *testing.T) {
	t.Parallel()

	src := `package p
type Base struct{}
type S struct {
	*Base
	Other int
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "s.go", src, parser.ParseComments)
	require.NoError(t, err)

	var st *ast.StructType
	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok || ts.Name == nil || ts.Name.Name != "S" {
			return true
		}
		s, ok := ts.Type.(*ast.StructType)
		require.True(t, ok)
		st = s
		return false
	})
	require.NotNil(t, st)

	super := firstEmbedName(st, fset)
	require.Equal(t, "Base", super)
}

func TestReceiverBaseIdent_HandlesIdentAndPointer(t *testing.T) {
	t.Parallel()

	require.Equal(t, "T", receiverBaseIdent(&ast.Ident{Name: "T"}))
	require.Equal(t, "T", receiverBaseIdent(&ast.StarExpr{X: &ast.Ident{Name: "T"}}))
}

func TestFieldListTypes_DuplicatesTypesForMultiNamedParams(t *testing.T) {
	t.Parallel()

	src := `package p
func f(a, b int, c string, d ...float64) {}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "f.go", src, 0)
	require.NoError(t, err)

	var ft *ast.FuncType
	ast.Inspect(file, func(n ast.Node) bool {
		fd, ok := n.(*ast.FuncDecl)
		if !ok || fd.Name == nil || fd.Name.Name != "f" {
			return true
		}
		ft = fd.Type
		return false
	})
	require.NotNil(t, ft)

	types := fieldListTypes(ft.Params, fset)
	require.Equal(t, []string{"int", "int", "string", "...float64"}, types)
}

func TestExprString_PrintsComplexTypes(t *testing.T) {
	t.Parallel()

	// map[string][]int
	expr := &ast.MapType{
		Key: &ast.Ident{Name: "string"},
		Value: &ast.ArrayType{
			Elt: &ast.Ident{Name: "int"},
		},
	}

	fset := token.NewFileSet()
	s := exprString(expr, fset)
	require.Equal(t, "map[string][]int", s)
}

func TestExtractMethodsForType_SortsAndIncludesUnexported(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	// Get typeSpec for Developer from parsed package
	st, ts, found := ins.findStruct("Developer")
	require.True(t, found)
	require.NotNil(t, st)
	require.NotNil(t, ts)

	methods := ins.extractMethodsForType(ts)
	require.NotEmpty(t, methods)

	// Ensure unexported method is included
	var names []string
	for _, m := range methods {
		names = append(names, m.Name)
	}
	require.Contains(t, names, "getMainLanguage")
	require.Contains(t, names, "Work")
	require.Contains(t, names, "GetSalary")

	// Ensure sorted ascending by name
	require.True(t, sort.StringsAreSorted(names), "methods must be sorted by name, got: %v", names)
}

func TestExtractMethodsForType_MethodSignatureParamsAndReturns(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	_, ts, found := ins.findStruct("Manager")
	require.True(t, found)
	require.NotNil(t, ts)

	methods := ins.extractMethodsForType(ts)

	byName := map[string]domain.Method{}
	for _, m := range methods {
		byName[m.Name] = m
	}

	// IncreaseBudget(amount float64) -> params ["float64"], no return
	inc, ok := byName["IncreaseBudget"]
	require.True(t, ok)
	require.Equal(t, []string{"float64"}, inc.Params)
	require.Equal(t, "", inc.ReturnType)

	// GetTeamInfo() (int, []string)
	gti, ok := byName["GetTeamInfo"]
	require.True(t, ok)
	require.Empty(t, gti.Params)
	require.Equal(t, "(int, []string)", gti.ReturnType)
}

// ---------Тесты для ast_relations.go-------------

func TestBuildEmbedHierarchy_ManagerChain(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	h := ins.buildEmbedHierarchy("Manager")
	require.NotNil(t, h)

	require.Contains(t, h, "Manager")
	h1 := h["Manager"]
	require.Contains(t, h1, "Employee")
	h2 := h1["Employee"]
	require.Contains(t, h2, "Person")

	require.Empty(t, h2["Person"])
}

func TestBuildEmbedHierarchy_DogToAnimal(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	h := ins.buildEmbedHierarchy("Dog")
	require.NotNil(t, h)

	require.Contains(t, h, "Dog")
	require.Contains(t, h["Dog"], "Animal")
}

func TestBuildEmbedHierarchy_StopsWhenStructNotFound(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	h := ins.buildEmbedHierarchy("NoSuchStruct")
	require.NotNil(t, h)

	require.Contains(t, h, "NoSuchStruct")
	require.Empty(t, h["NoSuchStruct"])
}

func TestFindImplementedInterfaces_DogSpeakerRunnerOnly(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	_, ts, found := ins.findStruct("Dog")
	require.True(t, found)
	require.NotNil(t, ts)

	ifaces := ins.findImplementedInterfaces(ts)

	// Dog implements Speaker and Runner.
	require.Contains(t, ifaces, "Speaker")
	require.Contains(t, ifaces, "Runner")

	// Dog should NOT implement Worker (this catches the earlier bug "all interfaces returned").
	require.NotContains(t, ifaces, "Worker")
}

func TestFindImplementedInterfaces_DeveloperImplementsWorker(t *testing.T) {
	t.Parallel()

	ins, err := NewInspector(testdataPath)
	require.NoError(t, err)

	_, ts, found := ins.findStruct("Developer")
	require.True(t, found)
	require.NotNil(t, ts)

	ifaces := ins.findImplementedInterfaces(ts)
	require.Contains(t, ifaces, "Worker")
}

func TestInterfaceSatisfied_ReturnsFalseForEmbeddedInterface(t *testing.T) {
	t.Parallel()

	it := &ast.InterfaceType{
		Methods: &ast.FieldList{
			List: []*ast.Field{
				{Names: nil, Type: &ast.Ident{Name: "J"}}, // embedded interface
			},
		},
	}

	ok := interfaceSatisfied(it, map[string]funcSig{}, token.NewFileSet())
	require.False(t, ok)
}
