package user

import (
	"bytes"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

func constrained(objects ...astral.Object) *astral.Bundle {
	bundle := astral.NewBundle()
	for _, o := range objects {
		if err := bundle.Append(o); err != nil {
			panic(err)
		}
	}
	return bundle
}

func TestSeeSwarmActionRoundTrip(t *testing.T) {
	entry, err := astral.ResolveObjectID(new(astral.String8))
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	for _, tc := range []struct {
		name    string
		entryID *astral.ObjectID
	}{
		{"whole swarm", nil},
		{"one entry", entry},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			sent := &SeeSwarmAction{Check: auth.NewCheck(nil), EntryID: tc.entryID}

			if _, err := sent.WriteTo(&buf); err != nil {
				t.Fatalf("write: %v", err)
			}

			var got SeeSwarmAction
			if _, err := got.ReadFrom(&buf); err != nil {
				t.Fatalf("read: %v", err)
			}

			if got.Nonce != sent.Nonce {
				t.Fatalf("nonce: got %v, want %v", got.Nonce, sent.Nonce)
			}
			if (got.EntryID == nil) != (tc.entryID == nil) ||
				got.EntryID != nil && !got.EntryID.IsEqual(tc.entryID) {
				t.Fatalf("entry id: got %v, want %v", got.EntryID, tc.entryID)
			}
		})
	}
}

// TestSwarmActionsRefuseConstrainedPermits is the deferral bar: neither action
// evaluates a constraint, and an action that does not evaluate one is permitted
// regardless of it — so a permit its issuer narrowed must be refused outright
// rather than honoured in full.
func TestSwarmActionsRefuseConstrainedPermits(t *testing.T) {
	for _, tc := range []struct {
		name   string
		action auth.Authorizable
	}{
		{"see_swarm", &SeeSwarmAction{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unconstrained := &auth.Clause{Type: astral.String8(tc.action.ObjectType())}
			if !unconstrained.Allows(tc.action) {
				t.Fatal("an unconstrained permit must allow its own action")
			}

			narrowed := &auth.Clause{
				Type:        astral.String8(tc.action.ObjectType()),
				Constraints: constrained(astral.NewString8("some later narrowing")),
			}
			if narrowed.Allows(tc.action) {
				t.Fatal("a permit carrying a constraint this action cannot evaluate must be refused")
			}
		})
	}
}
