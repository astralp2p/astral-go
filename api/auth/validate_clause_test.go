package auth

import (
	"errors"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

// needsConstraintsAction is an action that accepts exactly one String8 "good".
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

type plainAction struct{ Check }

func (plainAction) ObjectType() string { return "test.auth.plain_action" }

func (a plainAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *plainAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

type testRole struct{ RoleCheck }

func (testRole) ObjectType() string { return "test.auth.test_role" }

func (r testRole) WriteTo(w io.Writer) (n int64, err error) { return astral.Objectify(&r).WriteTo(w) }

func (r *testRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func init() {
	astral.MustAdd(&needsConstraintsAction{})
	astral.MustAdd(&plainAction{})
	astral.MustAdd(&testRole{})
}

func bundleOf(objects ...astral.Object) *astral.Bundle {
	b := astral.NewBundle()
	if err := b.Append(objects...); err != nil {
		panic(err)
	}
	return b
}

func TestValidateClause(t *testing.T) {
	const needs = "test.auth.needs_constraints_action"
	const plain = "test.auth.plain_action"
	const role = "test.auth.test_role"

	for _, tc := range []struct {
		name      string
		clause    *Clause
		requested bool
		refused   string // empty: passes; otherwise the refusal after "invalid clause: "
	}{
		{"nil clause", nil, false, "missing type"},
		{"empty type", &Clause{}, false, "missing type"},
		{"unknown type", &Clause{Type: "mod.nope.action"}, false, "mod.nope.action: unknown type"},
		{"plain action delegated", &Clause{Type: plain, Delegation: 2}, false, ""},
		{"requested plain action", &Clause{Type: plain}, true, ""},
		{"plain action with constraints", &Clause{Type: plain, Constraints: bundleOf(astral.NewString8("x"))}, false, plain + ": takes no constraints"},
		{"plain action with an empty bundle", &Clause{Type: plain, Constraints: astral.NewBundle()}, false, ""},
		{"role at delegation 0", &Clause{Type: role}, false, ""},
		{"role at delegation 1", &Clause{Type: role, Delegation: 1}, false, role + ": a role is not delegable"},
		{"requested role", &Clause{Type: role}, true, role + ": a role is not requestable"},
		{"bare role check", &Clause{Type: "mod.auth.role_check"}, false, "mod.auth.role_check: a bare role check is not a role"},
		{"requested bare role check", &Clause{Type: "mod.auth.role_check"}, true, "mod.auth.role_check: a bare role check is not a role"},
		{"register signer delegated", &Clause{Type: "mod.crypto.register_signer_action", Delegation: 2}, false, ""},
		{"register signer requested", &Clause{Type: "mod.crypto.register_signer_action"}, true, ""},
		{"register signer with constraints", &Clause{Type: "mod.crypto.register_signer_action", Constraints: bundleOf(astral.NewString8("x"))}, false, "mod.crypto.register_signer_action: takes no constraints"},
		{"role with constraints", &Clause{Type: role, Constraints: bundleOf(astral.NewString8("x"))}, false, role + ": a role clause cannot carry constraints"},
		{"constrained action delegated", &Clause{Type: needs, Constraints: bundleOf(astral.NewString8("good")), Delegation: 2}, false, ""},
		{"requested constrained action", &Clause{Type: needs, Constraints: bundleOf(astral.NewString8("good"))}, true, ""},
		{"required constraints missing", &Clause{Type: needs}, false, needs + ": requires constraints"},
		{"required constraints empty", &Clause{Type: needs, Constraints: astral.NewBundle()}, false, needs + ": requires constraints"},
		{"validator refuses", &Clause{Type: needs, Constraints: bundleOf(astral.NewString8("bad"))}, false, needs + ": want good"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateClause(tc.clause, tc.requested)
			if tc.refused == "" {
				if err != nil {
					t.Fatalf("ValidateClause: %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, ErrInvalidClause) {
				t.Fatalf("ValidateClause: %v, want ErrInvalidClause", err)
			}
			if want := "invalid clause: " + tc.refused; err.Error() != want {
				t.Errorf("error = %q, want %q", err.Error(), want)
			}
		})
	}
}
