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

// TestSeeSwarmClauseTakesNoConstraints: the action may be a clause, and a constrained one is refused.
func TestSeeSwarmClauseTakesNoConstraints(t *testing.T) {
	typ := astral.String8(SeeSwarmAction{}.ObjectType())
	if err := auth.ValidateClause(&auth.Clause{Type: typ}, false); err != nil {
		t.Fatalf("clause refused: %v", err)
	}
	constraints := astral.NewBundle()
	if err := constraints.Append(astral.NewString8("x")); err != nil {
		t.Fatal(err)
	}
	if auth.ValidateClause(&auth.Clause{Type: typ, Constraints: constraints}, false) == nil {
		t.Fatal("constrained clause accepted")
	}
}
