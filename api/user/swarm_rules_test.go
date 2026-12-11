package user

import (
	"bytes"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// An entry's ID is the ID of its signed form, stable across a round trip and
// different from the body's ID, so a reference made from the stored entry
// finds it again.
func TestEntryID_IsTheSignedForm(t *testing.T) {
	for _, e := range signedEntries() {
		id, err := astral.ResolveObjectID(e)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if _, err := astral.Encode(&buf, e); err != nil {
			t.Fatalf("%s: encode: %v", e.ObjectType(), err)
		}
		got, _, err := astral.Decode(&buf)
		if err != nil {
			t.Fatalf("%s: decode: %v", e.ObjectType(), err)
		}
		gotID, err := astral.ResolveObjectID(got)
		if err != nil || *gotID != *id {
			t.Errorf("%s: entry ID changed across a round trip", e.ObjectType())
		}

		var body astral.Object
		switch s := e.(type) {
		case *SignedContractRequest:
			body = s.ContractRequest
		case *SignedJoinRequest:
			body = s.JoinRequest
		case *SignedExpelRequest:
			body = s.ExpelRequest
		case *SignedApproval:
			body = s.Approval
		case *SignedDecline:
			body = s.Decline
		}
		bodyID, err := astral.ResolveObjectID(body)
		if err != nil || *bodyID == *id {
			t.Errorf("%s: entry ID must differ from the body's ID", e.ObjectType())
		}
	}
}

func TestExpelAction(t *testing.T) {
	sent := &ExpelAction{Action: auth.NewAction(astral.GenerateIdentity()), Subject: astral.GenerateIdentity()}
	var buf bytes.Buffer
	if _, err := sent.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	var got ExpelAction
	if _, err := got.ReadFrom(&buf); err != nil {
		t.Fatal(err)
	}
	if !got.Subject.IsEqual(sent.Subject) || got.Nonce != sent.Nonce {
		t.Error("ExpelAction changed across a round trip")
	}
	if !got.ApplyConstraints(nil) || got.ApplyConstraints(constrained(astral.NewString8("x"))) {
		t.Error("ExpelAction refuses constraints")
	}
}
