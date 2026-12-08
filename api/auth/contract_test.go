package auth

import (
	"bytes"
	"encoding/hex"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/astral"
)

func TestPermitRoundTrip(t *testing.T) {
	p := &Permit{Action: "test.action", Delegation: 3}

	var buf bytes.Buffer
	_, err := p.WriteTo(&buf)
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	var bin Permit
	_, err = bin.ReadFrom(&buf)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if bin.Action != p.Action || bin.Delegation != p.Delegation {
		t.Fatalf("binary round-trip: got %+v, want %+v", bin, *p)
	}

	j, err := p.MarshalJSON()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var js Permit
	err = js.UnmarshalJSON(j)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if js.Action != p.Action || js.Delegation != p.Delegation {
		t.Fatalf("json round-trip: got %+v, want %+v", js, *p)
	}
}

// goldenContracts were written by astral-go main cff1c5d1 for the claim
// membership of the secp256k1 generator G to 2G, expiring 2027-12-08 00:00:00
// UTC, without and with a RequestID: encoded is astral.EncodeBytes, id is
// astral.ResolveObjectID. Interim and main must agree on both, byte for byte.
var goldenContracts = []struct {
	name      string
	requestID *astral.ObjectID
	encoded   string
	id        string
}{
	{
		name:    "nil request id",
		encoded: "116d6f642e617574682e636f6e7472616374010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f817980102c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee50000000101216d6f642e757365722e70726976696c656765645f6d656d6265725f616374696f6e0000195f280aa9d8000000",
		id:      "data1ear73ftzzqitgrsneg4osijwkup9g6uiffotic6q64uw91xqhfu3g",
	},
	{
		name:      "set request id",
		requestID: goldenRequestID(),
		encoded:   "116d6f642e617574682e636f6e7472616374010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f817980102c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee50000000101216d6f642e757365722e70726976696c656765645f6d656d6265725f616374696f6e0000195f280aa9d800000100000000000004d2abababababababababababababababababababababababababababababababab",
		id:        "data1mjttfaf9gwswock4i7zhgheosfx3fuegqpfx4c9k8papd8azw1igi",
	},
}

func goldenRequestID() *astral.ObjectID {
	id := &astral.ObjectID{Size: 1234}
	copy(id.Hash[:], bytes.Repeat([]byte{0xab}, 32))
	return id
}

func goldenContract(t *testing.T, requestID *astral.ObjectID) *Contract {
	t.Helper()
	issuer, err := astral.ParseIdentity("0279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798")
	if err != nil {
		t.Fatalf("issuer: %v", err)
	}
	subject, err := astral.ParseIdentity("02c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee5")
	if err != nil {
		t.Fatalf("subject: %v", err)
	}
	return &Contract{
		Issuer:    issuer,
		Subject:   subject,
		Permits:   []*Permit{{Action: "mod.user.privileged_member_action"}},
		ExpiresAt: astral.Time(time.Date(2027, 12, 8, 0, 0, 0, 0, time.UTC)),
		RequestID: requestID,
	}
}

func TestContractEncodingMatchesMainGolden(t *testing.T) {
	for _, g := range goldenContracts {
		t.Run(g.name, func(t *testing.T) {
			c := goldenContract(t, g.requestID)

			b, err := astral.EncodeBytes(c)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			if got := hex.EncodeToString(b); got != g.encoded {
				t.Fatalf("encoding:\n got %v\nwant %v", got, g.encoded)
			}
			id, err := astral.ResolveObjectID(c)
			if err != nil {
				t.Fatalf("object id: %v", err)
			}
			if id.String() != g.id {
				t.Fatalf("object id: got %v, want %v", id, g.id)
			}
		})
	}
}

func TestContractDecodesByTypeName(t *testing.T) {
	for _, g := range goldenContracts {
		t.Run(g.name, func(t *testing.T) {
			raw, err := hex.DecodeString(g.encoded)
			if err != nil {
				t.Fatalf("hex: %v", err)
			}
			obj, _, err := astral.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			c, ok := obj.(*Contract)
			if !ok {
				t.Fatalf("decoded %T, want *Contract", obj)
			}
			assertSameRequestID(t, c.RequestID, g.requestID)

			again, err := astral.EncodeBytes(c)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			if !bytes.Equal(again, raw) {
				t.Fatal("the decoded contract encodes to other bytes")
			}
		})
	}
}

func TestContractRequestIDJSONRoundTrip(t *testing.T) {
	for _, g := range goldenContracts {
		t.Run(g.name, func(t *testing.T) {
			j, err := goldenContract(t, g.requestID).MarshalJSON()
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var c Contract
			if err := c.UnmarshalJSON(j); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			assertSameRequestID(t, c.RequestID, g.requestID)
		})
	}
}

// contractWithoutRequestID is the field layout of Contract before RequestID.
type contractWithoutRequestID struct {
	Issuer    *astral.Identity
	Subject   *astral.Identity
	Permits   []*Permit
	ExpiresAt astral.Time
}

// legacyContractBytes writes c's fields in the layout before RequestID.
func legacyContractBytes(t *testing.T, c *Contract) []byte {
	t.Helper()
	var buf bytes.Buffer
	if _, err := astral.Objectify(&contractWithoutRequestID{c.Issuer, c.Subject, c.Permits, c.ExpiresAt}).WriteTo(&buf); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	return buf.Bytes()
}

// TestNilRequestIDWritesOneByte pins that RequestID was appended: the earlier
// fields keep their bytes and a nil RequestID adds only its nil flag.
func TestNilRequestIDWritesOneByte(t *testing.T) {
	c := goldenContract(t, nil)

	var current bytes.Buffer
	if _, err := c.WriteTo(&current); err != nil {
		t.Fatalf("write: %v", err)
	}
	if want := append(legacyContractBytes(t, c), 0); !bytes.Equal(current.Bytes(), want) {
		t.Fatalf("payload:\n got %x\nwant %x", current.Bytes(), want)
	}
}

// TestLegacyContractDoesNotDecode records the compatibility impact of
// RequestID: a contract written in the earlier layout fails to decode. New
// swarms only (D11).
func TestLegacyContractDoesNotDecode(t *testing.T) {
	legacy := legacyContractBytes(t, goldenContract(t, nil))

	var got Contract
	if _, err := got.ReadFrom(bytes.NewReader(legacy)); err == nil {
		t.Fatal("a legacy contract decoded; update the compatibility note on Contract.RequestID")
	}
}

// TestSignableHashCoversRequestID shows the link is bound by the contract's
// ObjectID, and so by every signature over it.
func TestSignableHashCoversRequestID(t *testing.T) {
	other := goldenRequestID()
	other.Hash[0] ^= 1

	seen := map[string]string{}
	for name, requestID := range map[string]*astral.ObjectID{"nil": nil, "golden": goldenRequestID(), "other": other} {
		c := goldenContract(t, requestID)
		id, err := astral.ResolveObjectID(c)
		if err != nil {
			t.Fatalf("%v: object id: %v", name, err)
		}
		hash := c.SignableHash()
		if !bytes.Equal(hash, id.Hash[:]) {
			t.Fatalf("%v: the signable hash is not the ObjectID hash", name)
		}
		if prev, dup := seen[string(hash)]; dup {
			t.Fatalf("request ids %v and %v sign the same hash", prev, name)
		}
		seen[string(hash)] = name
	}
}

func assertSameRequestID(t *testing.T, got, want *astral.ObjectID) {
	t.Helper()
	if (got == nil) != (want == nil) || (got != nil && *got != *want) {
		t.Fatalf("request id: got %v, want %v", got, want)
	}
}
