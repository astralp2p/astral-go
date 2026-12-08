package user

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

// TestEveryObjectTypeInApiUserIsRegistered reads every ObjectType method in
// this package's source and checks that astral.New makes a value of the same
// Go type for the name it returns, so astral.Decode reads every type the
// package declares.
//
// why: astral-go has no blueprint check script; a type left out of
// astral.MustAdd encodes but does not decode by its type name.
func TestEveryObjectTypeInApiUserIsRegistered(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	found := 0
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatalf("parse %v: %v", file, err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "ObjectType" {
				continue
			}
			found++
			goType := receiverType(fn.Recv.List[0].Type)
			typeName, ok := returnedString(fn)
			if !ok {
				t.Errorf("%v: %v.ObjectType does not return a string literal", fset.Position(fn.Pos()), goType)
				continue
			}
			obj := astral.New(typeName)
			if obj == nil {
				t.Errorf("%v (%v) is not registered", goType, typeName)
				continue
			}
			if got := reflect.Indirect(reflect.ValueOf(obj)).Type().Name(); got != goType {
				t.Errorf("%v makes a %v, want %v", typeName, got, goType)
			}
		}
	}
	if found == 0 {
		t.Fatal("found no ObjectType method")
	}
}

func receiverType(expr ast.Expr) string {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// returnedString returns the literal of a body that is only `return "<name>"`.
func returnedString(fn *ast.FuncDecl) (string, bool) {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return "", false
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return "", false
	}
	lit, ok := ret.Results[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}
