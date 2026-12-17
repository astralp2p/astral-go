package auth

import (
	"bytes"
	"encoding/hex"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/astral"
)

// startingContractHex is a Contract encoded by astral-go 0244df59, where Contract
// held Permits and Permit held Action. Its field order is the one Contract and
// Clause keep.
const startingContractHex = "010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f817980102c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee50000000301166d6f642e757365722e6d656d6265725f616374696f6e000001136d6f642e7666732e726561645f616374696f6e01000000010000002a086964656e7469747902f9308a019258c31049344f85f89d5229b531c845836f99b08601f113bce036f902011b6d6f642e617574682e7365655f6f626a656374735f616374696f6e000118fae27693b400000100000000000000070102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20"

func TestContractDecodesFromTheStartingLayout(t *testing.T) {
	raw, err := hex.DecodeString(startingContractHex)
	if err != nil {
		t.Fatal(err)
	}

	var c Contract
	if _, err := c.ReadFrom(bytes.NewReader(raw)); err != nil {
		t.Fatalf("read: %v", err)
	}

	if got := c.Issuer.String(); got != "0279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798" {
		t.Errorf("issuer %s", got)
	}
	if got := c.Subject.String(); got != "02c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee5" {
		t.Errorf("subject %s", got)
	}

	want := []struct {
		typ        string
		delegation astral.Uint8
	}{
		{"mod.user.member_action", 0},
		{"mod.vfs.read_action", 2},
		{"mod.auth.see_objects_action", 1},
	}
	if len(c.Clauses) != len(want) {
		t.Fatalf("%d clauses; want %d", len(c.Clauses), len(want))
	}
	for i, w := range want {
		if string(c.Clauses[i].Type) != w.typ || c.Clauses[i].Delegation != w.delegation {
			t.Errorf("clause %d is %s/%d; want %s/%d", i, c.Clauses[i].Type, c.Clauses[i].Delegation, w.typ, w.delegation)
		}
	}

	if c.Clauses[0].Constraints != nil || c.Clauses[2].Constraints != nil {
		t.Error("clauses 0 and 2 carry constraints; want none")
	}
	cs := c.Clauses[1].Constraints
	if cs == nil || len(cs.Objects()) != 1 {
		t.Fatalf("clause 1 constraints %v; want one identity", cs)
	}
	id, ok := cs.Objects()[0].(*astral.Identity)
	if !ok || id.String() != "02f9308a019258c31049344f85f89d5229b531c845836f99b08601f113bce036f9" {
		t.Errorf("constraint %v", cs.Objects()[0])
	}

	if !c.ExpiresAt.Time().Equal(time.Unix(1800000000, 0)) {
		t.Errorf("expires %v", c.ExpiresAt.Time())
	}
	if c.RequestID == nil || c.RequestID.Size != 7 || c.RequestID.Hash[0] != 1 || c.RequestID.Hash[31] != 32 {
		t.Errorf("request id %v", c.RequestID)
	}

	var out bytes.Buffer
	if _, err := c.WriteTo(&out); err != nil {
		t.Fatalf("write: %v", err)
	}
	if !bytes.Equal(out.Bytes(), raw) {
		t.Errorf("re-encoding differs:\n got %x\nwant %x", out.Bytes(), raw)
	}
}
