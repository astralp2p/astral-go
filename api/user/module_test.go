package user

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

// TestOpConstantsUnique reads every string constant in module.go and checks
// that each names a user op and that no two name the same op.
//
// why: a client sends the constant as the op name, so a copied constant
// that names another op still builds and calls the wrong op.
func TestOpConstantsUnique(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "module.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	names := map[string]string{}
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, value := range spec.Values {
			lit, ok := value.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			name, _ := strconv.Unquote(lit.Value)
			constant := spec.Names[i].Name
			if !strings.HasPrefix(name, "user.") {
				t.Errorf("%v = %q does not name a user op", constant, name)
			}
			if other, ok := names[name]; ok {
				t.Errorf("%v and %v both name %q", other, constant, name)
			}
			names[name] = constant
		}
		return false
	})
	if len(names) == 0 {
		t.Fatal("found no op constant")
	}
}
