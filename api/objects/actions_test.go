package objects

import (
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

func TestReadAndSearchClausesTakeNoConstraints(t *testing.T) {
	constrained := astral.NewBundle()
	if err := constrained.Append(astral.NewError("x")); err != nil {
		t.Fatal(err)
	}

	for _, action := range []astral.Object{&ReadObjectAction{}, &SearchObjectAction{}} {
		typ := astral.String8(action.ObjectType())

		if err := auth.ValidateClause(&auth.Clause{Type: typ}, false); err != nil {
			t.Errorf("%s: unconstrained clause refused: %v", typ, err)
		}
		if err := auth.ValidateClause(&auth.Clause{Type: typ, Constraints: astral.NewBundle()}, false); err != nil {
			t.Errorf("%s: empty bundle refused: %v", typ, err)
		}
		if err := auth.ValidateClause(&auth.Clause{Type: typ, Constraints: constrained}, false); err == nil {
			t.Errorf("%s: constrained clause accepted", typ)
		}
	}
}
