package auth

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

// needsConstraintsAction is a test-local action that requires constraints and
// validates them: it accepts exactly one String8 "good".
type needsConstraintsAction struct {
	Check
}

func (needsConstraintsAction) ObjectType() string { return "test.auth.needs_constraints_action" }

func (a needsConstraintsAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *needsConstraintsAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (a needsConstraintsAction) ApplyConstraints(cs *astral.Bundle) bool {
	return a.ValidateConstraints(cs) == nil
}

func (needsConstraintsAction) ValidateConstraints(cs *astral.Bundle) error {
	if cs == nil || len(cs.Objects()) != 1 {
		return errors.New("want one constraint")
	}
	if s, ok := cs.Objects()[0].(*astral.String8); !ok || *s != "good" {
		return errors.New("want good")
	}
	return nil
}

func init() { astral.MustAdd(&needsConstraintsAction{}) }

func bundleOf(objects ...astral.Object) *astral.Bundle {
	b := astral.NewBundle()
	if err := b.Append(objects...); err != nil {
		panic(err)
	}
	return b
}

func TestValidatePermit(t *testing.T) {
	const needs = "test.auth.needs_constraints_action"

	for _, tc := range []struct {
		name    string
		permit  *Clause
		refused string // empty: passes; otherwise a substring of the refusal
	}{
		{"nil clause", nil, "missing type"},
		{"empty type", &Clause{}, "missing type"},
		{"unknown action", &Clause{Type: "mod.nope.action"}, "mod.nope.action: unknown type"},
		{"unconstrained node action", &Clause{Type: "mod.auth.see_node_state_action"}, ""},
		{"node action with constraints is written as sent", &Clause{Type: "mod.auth.see_node_state_action", Constraints: bundleOf(astral.NewString8("x"))}, ""},
		{"serve objects with constraints", &Clause{Type: "mod.auth.serve_objects_action", Constraints: bundleOf(astral.NewString8("describer"))}, ""},
		{"non-constrainable action with constraints", &Clause{Type: "mod.auth.sudo_action", Constraints: bundleOf(astral.NewString8("x"))}, ""},
		{"required constraints missing", &Clause{Type: needs}, needs + ": requires constraints"},
		{"required constraints empty", &Clause{Type: needs, Constraints: astral.NewBundle()}, needs + ": requires constraints"},
		{"validator refuses", &Clause{Type: needs, Constraints: bundleOf(astral.NewString8("bad"))}, needs + ": want good"},
		{"validator accepts", &Clause{Type: needs, Constraints: bundleOf(astral.NewString8("good"))}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateClause(tc.permit)
			if tc.refused == "" {
				if err != nil {
					t.Fatalf("ValidateClause: %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("ValidateClause: nil, want refusal %q", tc.refused)
			}
			if !errors.Is(err, ErrInvalidClause) {
				t.Errorf("errors.Is(%v, ErrInvalidClause) = false", err)
			}
			if want := "invalid clause: " + tc.refused; err.Error() != want {
				t.Errorf("error = %q, want %q", err.Error(), want)
			}
			if !strings.HasPrefix(err.Error(), ErrInvalidClause.Error()) {
				t.Errorf("error %q lacks prefix %q", err, ErrInvalidClause)
			}
		})
	}
}
