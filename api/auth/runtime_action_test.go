package auth

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

// registered registers a struct type at runtime and returns its name.
func registered(t *testing.T, name string, fields ...astral.Field) string {
	t.Helper()

	if _, err := astral.Register(astral.NewBlueprint(name, fields...)); err != nil {
		t.Fatalf("register %v: %v", name, err)
	}
	return name
}

func checkField() astral.Field {
	return astral.Field{Name: "Check", Spec: &astral.RefSpec{Type: "mod.auth.check"}}
}

func stringField(name string) astral.Field {
	return astral.Field{Name: astral.String16(name), Spec: &astral.PrimitiveSpec{PrimitiveType: "string8"}}
}

func newRuntime(t *testing.T, typ string) *astral.RuntimeObject {
	t.Helper()

	o, ok := astral.New(typ).(*astral.RuntimeObject)
	if !ok {
		t.Fatalf("%v is %T, want a runtime object", typ, astral.New(typ))
	}
	return o
}

func TestActorOf(t *testing.T) {
	action := registered(t, "test.auth.runtime.read_action", checkField(), stringField("Page"))
	other := registered(t, "test.auth.runtime.check_is_text", stringField("Check"))
	none := registered(t, "test.auth.runtime.no_check", stringField("Page"))
	ptr := registered(t, "test.auth.runtime.check_pointer", astral.Field{Name: "Check", Spec: &astral.PtrSpec{Type: "mod.auth.check"}})

	for _, tc := range []struct {
		name string
		obj  astral.Object
		want bool
	}{
		{"compiled action", &plainAction{}, true},
		{"compiled role", &testRole{}, true},
		{"registered action", newRuntime(t, action), true},
		{"Check of another type", newRuntime(t, other), false},
		{"no Check", newRuntime(t, none), false},
		{"absent Check", newRuntime(t, ptr), false},
		{"bare check", &Check{}, false},
		{"bare role check", &RoleCheck{}, false},
		{"plain object", astral.NewString8("x"), false},
		{"unparsed object", astral.NewUnparsedObject(action, nil), false},
		{"nil", nil, false},
	} {
		holder, ok := ActorOf(tc.obj)
		if ok != tc.want || (holder != nil) != tc.want {
			t.Errorf("%s: ActorOf = %v, %v; want %v", tc.name, holder, ok, tc.want)
		}
	}
}

// The holder is the object's own check: an actor set on it is the one the object sends, in both encodings.
func TestActorOfSetsTheActorTheObjectSends(t *testing.T) {
	action := newRuntime(t, registered(t, "test.auth.runtime.sent_action", checkField(), stringField("Page")))
	if err := action.Set("Page", "home"); err != nil {
		t.Fatal(err)
	}
	holder, _ := ActorOf(action)
	id := astral.GenerateIdentity()
	holder.SetActor(id)

	raw, err := astral.EncodeBytes(action)
	if err != nil {
		t.Fatal(err)
	}
	decoded, _, err := astral.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	text, err := json.Marshal(action)
	if err != nil {
		t.Fatal(err)
	}
	fromJSON := newRuntime(t, action.ObjectType())
	if err = json.Unmarshal(text, fromJSON); err != nil {
		t.Fatal(err)
	}

	for name, o := range map[string]astral.Object{"binary": decoded, "json": fromJSON} {
		got, ok := ActorOf(o)
		if !ok || !got.Actor().IsEqual(id) {
			t.Errorf("%s: actor lost: %v", name, got)
		}
		if page := o.(*astral.RuntimeObject).Get("Page").(*astral.String8); *page != "home" {
			t.Errorf("%s: Page = %v", name, *page)
		}
	}
}

func TestValidateClauseOfRuntimeTypes(t *testing.T) {
	action := registered(t, "test.auth.runtime.clause_action", checkField())
	object := registered(t, "test.auth.runtime.clause_object", stringField("Page"))
	limit := bundleOf(astral.NewString8("x"))
	unknown := bundleOf(astral.NewUnparsedObject("test.auth.runtime.never", []byte{1}))

	for _, tc := range []struct {
		name      string
		clause    *Clause
		requested bool
		refused   string
		unknown   bool
	}{
		{"action", &Clause{Type: astral.String8(action), Delegation: 2}, false, "", false},
		{"action with constraints", &Clause{Type: astral.String8(action), Constraints: limit}, false, "", false},
		{"requested action", &Clause{Type: astral.String8(action)}, true, action + ": a type registered at runtime is not requestable", false},
		{"unknown constraint", &Clause{Type: astral.String8(action), Constraints: unknown}, false, action + ": constraint test.auth.runtime.never: unknown type", true},
		{"unknown constraint on a compiled action", &Clause{Type: "test.auth.plain_action", Constraints: unknown}, false, "test.auth.plain_action: constraint test.auth.runtime.never: unknown type", true},
		{"unknown type", &Clause{Type: "test.auth.runtime.never"}, false, "test.auth.runtime.never: unknown type", true},
		{"not an action", &Clause{Type: astral.String8(object)}, false, object + ": not a role or an action", false},
		{"compiled object", &Clause{Type: "string8"}, false, "string8: not a role or an action", false},
		{"bare check", &Clause{Type: "mod.auth.check"}, false, "mod.auth.check: not a role or an action", false},
	} {
		err := ValidateClause(tc.clause, tc.requested)
		if tc.refused == "" {
			if err != nil {
				t.Errorf("%s: %v, want nil", tc.name, err)
			}
			continue
		}
		if err == nil || err.Error() != "invalid clause: "+tc.refused {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.refused)
		}
		if errors.Is(err, ErrUnknownType) != tc.unknown {
			t.Errorf("%s: errors.Is(ErrUnknownType) = %v, want %v", tc.name, !tc.unknown, tc.unknown)
		}
	}
}

// A contract with a constraint this process does not know keeps its bytes, and with them its ID and signatures. The
// clause allows nothing, also when another constraint of it would.
func TestClauseKeepsAnUnknownConstraint(t *testing.T) {
	clause := &Clause{
		Type:        "test.auth.needs_constraints_action",
		Constraints: bundleOf(astral.NewUnparsedObject("test.auth.runtime.unseen", []byte{1, 2, 3}), astral.NewString8("good")),
		Delegation:  1,
	}
	contract := &Contract{
		Issuer:  astral.GenerateIdentity(),
		Subject: astral.GenerateIdentity(),
		Clauses: []*Clause{clause, {Type: "test.auth.plain_action"}},
	}
	raw, err := astral.EncodeBytes(contract)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := astral.DecodeAs[*Contract](raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	again, err := astral.EncodeBytes(decoded)
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatalf("encodes to other bytes (%v)", err)
	}
	if !bytes.Equal(contract.SignableHash(), decoded.SignableHash()) {
		t.Fatal("the signed hash changed")
	}

	got := decoded.Clauses[0]
	u, ok := got.Constraints.Objects()[0].(*astral.UnparsedObject)
	if !ok || u.Type != "test.auth.runtime.unseen" || !bytes.Equal(u.Payload, []byte{1, 2, 3}) {
		t.Fatalf("constraint = %#v", got.Constraints.Objects()[0])
	}
	if got.Delegation != 1 || got.Allows(&needsConstraintsAction{}) {
		t.Fatal("the clause lost its delegation or allows an action")
	}
	if decoded.Clauses[1].Constraints != nil || !decoded.Clauses[1].Allows(&plainAction{}) {
		t.Fatal("the clause beside it changed")
	}
}

// A constraint of a known type that does not decode still fails the clause.
func TestClauseRefusesAMalformedKnownConstraint(t *testing.T) {
	clause := &Clause{Type: "test.auth.plain_action", Constraints: bundleOf(astral.NewUnparsedObject("identity", []byte{1}))}
	raw, err := astral.EncodeBytes(clause)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = astral.DecodeAs[*Clause](raw); err == nil {
		t.Fatal("decoded a malformed identity")
	}
}

func TestClauseOnARuntimeActionWithConstraintsIsNotAllowedHere(t *testing.T) {
	typ := registered(t, "test.auth.runtime.judged_action", checkField())
	action := newRuntime(t, typ)

	if !(&Clause{Type: astral.String8(typ)}).Allows(action) {
		t.Error("a clause without constraints: want allow")
	}
	if (&Clause{Type: astral.String8(typ), Constraints: bundleOf(astral.NewString8("x"))}).Allows(action) {
		t.Error("a clause with constraints: want refuse, only an authority judges them")
	}
}

func TestConstrainedActionRoundTrip(t *testing.T) {
	action := newRuntime(t, registered(t, "test.auth.runtime.question_action", checkField()))
	holder, _ := ActorOf(action)
	holder.SetActor(astral.GenerateIdentity())
	q := &ConstrainedAction{Action: action, Constraints: []*astral.Bundle{bundleOf(astral.NewString8("a")), bundleOf(astral.NewString8("b"))}}
	want, err := astral.ResolveObjectID(q)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := astral.EncodeBytes(q)
	if err != nil {
		t.Fatal(err)
	}
	binary, err := astral.DecodeAs[*ConstrainedAction](raw)
	if err != nil {
		t.Fatal(err)
	}
	text, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	var fromJSON ConstrainedAction
	if err = json.Unmarshal(text, &fromJSON); err != nil {
		t.Fatalf("%v (from %s)", err, text)
	}
	for name, o := range map[string]*ConstrainedAction{"binary": binary, "json": &fromJSON} {
		if got, err := astral.ResolveObjectID(o); err != nil || !got.IsEqual(want) {
			t.Errorf("%s: ID %v (%v), want %v", name, got, err, want)
		}
	}
	if _, ok := ActorOf(q); ok {
		t.Error("the question counts as an action")
	}
}
