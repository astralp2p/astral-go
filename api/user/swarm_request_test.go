package user

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// The golden requests are filed by G for 2G, the secp256k1 generator and its
// double (private keys 1 and 2), at goldenFiledAt with the default Timeout.
const (
	goldenG  = "0279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798"
	golden2G = "02c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee5"
)

var goldenFiledAt = astral.Time(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))

func goldenIdentity(t *testing.T, s string) *astral.Identity {
	t.Helper()
	id, err := astral.ParseIdentity(s)
	if err != nil {
		t.Fatalf("identity %v: %v", s, err)
	}
	return id
}

func goldenContractRequest(t *testing.T) *ContractRequest {
	return &ContractRequest{
		FiledBy:  goldenIdentity(t, goldenG),
		Identity: goldenIdentity(t, golden2G),
		Permits: []*auth.Permit{
			{Action: "mod.auth.see_objects_action"},
			{Action: "mod.auth.store_objects_action", Delegation: 1},
		},
		FiledAt: goldenFiledAt,
		Timeout: RequestDeadline(goldenFiledAt),
	}
}

func goldenExpelRequest(t *testing.T) *ExpelRequest {
	return &ExpelRequest{
		FiledBy: goldenIdentity(t, goldenG),
		Subject: goldenIdentity(t, golden2G),
		FiledAt: goldenFiledAt,
		Timeout: RequestDeadline(goldenFiledAt),
	}
}

// goldenSig stands in for a signature; the codec does not check it.
func goldenSig() *crypto.Signature {
	return &crypto.Signature{Scheme: crypto.SchemeASN1, Data: bytes.Repeat([]byte{0x5a}, 8)}
}

// goldenRequests were written by astral-go main cff1c5d1: encoded is
// astral.EncodeBytes, id is astral.ResolveObjectID. Interim and main must
// agree on both, byte for byte.
var goldenRequests = []struct {
	name    string
	object  func(*testing.T) astral.Object
	encoded string
	id      string
}{
	{
		name:    "contract request",
		object:  func(t *testing.T) astral.Object { return goldenContractRequest(t) },
		encoded: "196d6f642e757365722e636f6e74726163745f72657175657374010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f817980102c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee500000002011b6d6f642e617574682e7365655f6f626a656374735f616374696f6e0000011d6d6f642e617574682e73746f72655f6f626a656374735f616374696f6e000118ef1e377c35000018ef217daceda000",
		id:      "data1mpaxtjy8aay4i6s9ik69dfd5xsw8w15nuj9yazugsctwqp5uefonw",
	},
	{
		name: "signed contract request",
		object: func(t *testing.T) astral.Object {
			return &SignedContractRequest{ContractRequest: goldenContractRequest(t), FiledBySig: goldenSig()}
		},
		encoded: "206d6f642e757365722e7369676e65645f636f6e74726163745f7265717565737401010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f817980102c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee500000002011b6d6f642e617574682e7365655f6f626a656374735f616374696f6e0000011d6d6f642e617574682e73746f72655f6f626a656374735f616374696f6e000118ef1e377c35000018ef217daceda000010461736e3100085a5a5a5a5a5a5a5a",
		id:      "data1c7grb1fh6iwf6juanj7a66rb5uau5wwafgjrgqi3k8x5z3y76z9ww",
	},
	{
		name:    "expel request",
		object:  func(t *testing.T) astral.Object { return goldenExpelRequest(t) },
		encoded: "166d6f642e757365722e657870656c5f72657175657374010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f817980102c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee518ef1e377c35000018ef217daceda000",
		id:      "data1g67g4kajwrtyr6onppa133y8iip9fk7fwx9ibbh5ox1z9onyp97pk",
	},
	{
		name: "signed expel request",
		object: func(t *testing.T) astral.Object {
			return &SignedExpelRequest{ExpelRequest: goldenExpelRequest(t), FiledBySig: goldenSig()}
		},
		encoded: "1d6d6f642e757365722e7369676e65645f657870656c5f7265717565737401010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f817980102c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee518ef1e377c35000018ef217daceda000010461736e3100085a5a5a5a5a5a5a5a",
		id:      "data1eqhumyk5waw1ewn3rqwqgh58f7fm4qnjrqyje74174n4ap4773mwc",
	},
}

// TestRequestsMatchMainGolden also decodes each vector by its type name and
// writes it back, so a reader that knows only the wire gets the same bytes.
func TestRequestsMatchMainGolden(t *testing.T) {
	for _, g := range goldenRequests {
		t.Run(g.name, func(t *testing.T) {
			obj := g.object(t)
			b, err := astral.EncodeBytes(obj)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			if got := hex.EncodeToString(b); got != g.encoded {
				t.Fatalf("encoding:\n got %v\nwant %v", got, g.encoded)
			}
			id, err := astral.ResolveObjectID(obj)
			if err != nil {
				t.Fatalf("object id: %v", err)
			}
			if id.String() != g.id {
				t.Fatalf("object id: got %v, want %v", id, g.id)
			}

			decoded, _, err := astral.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if decoded.ObjectType() != obj.ObjectType() {
				t.Fatalf("decoded %v, want %v", decoded.ObjectType(), obj.ObjectType())
			}
			again, err := astral.EncodeBytes(decoded)
			if err != nil {
				t.Fatalf("encode decoded: %v", err)
			}
			if !bytes.Equal(again, b) {
				t.Fatal("the decoded request encodes to other bytes")
			}
		})
	}
}

// The filer signs SignableHash. A reader that knows only the type name gets a
// request whose signature verifies against its Signer, and the signature fails
// once a permit changes, although the text shows only the permit count.
func TestSignedContractRequestDecodesByTypeName(t *testing.T) {
	priv := secp256k1.PrivKeyFromBytes(append(make([]byte, 31), 1)) // G
	r := goldenContractRequest(t)
	sig, err := ecdsa.SignASN1(rand.Reader, priv.ToECDSA(), r.SignableHash())
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	data, err := astral.EncodeBytes(&SignedContractRequest{
		ContractRequest: r,
		FiledBySig:      &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig},
	})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	obj, _, err := astral.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	got, ok := obj.(*SignedContractRequest)
	if !ok {
		t.Fatalf("decoded %T, want *SignedContractRequest", obj)
	}
	if got.IsNil() {
		t.Fatal("decoded request has no body")
	}
	if !got.Signer().IsEqual(r.FiledBy) {
		t.Fatalf("Signer is %v, want the filer %v", got.Signer(), r.FiledBy)
	}
	if len(got.Permits) != 2 || got.Permits[1].Delegation != 1 {
		t.Fatalf("permits changed across the wire: %+v", got.Permits)
	}
	text := got.SignableText()
	pub := got.Signer().PublicKey().ToECDSA()
	if !ecdsa.VerifyASN1(pub, got.SignableHash(), got.Signature().Data) {
		t.Fatal("decoded request does not verify")
	}

	got.Permits[1].Delegation = 2
	if ecdsa.VerifyASN1(pub, got.SignableHash(), got.Signature().Data) {
		t.Error("a request with another permit still verifies")
	}
	if got.SignableText() != text {
		t.Error("the text changed with a permit's delegation; it shows only the count")
	}
}

func TestSignedRequestsIsNil(t *testing.T) {
	for _, r := range []interface{ IsNil() bool }{
		(*SignedContractRequest)(nil), &SignedContractRequest{},
		(*SignedExpelRequest)(nil), &SignedExpelRequest{},
	} {
		if !r.IsNil() {
			t.Errorf("%T without a body is not nil", r)
		}
	}
}

// requestTimes is what TestValidTimeout and TestExpired read from both kinds.
type requestTimes interface {
	ValidTimeout() bool
	Expired(time.Time) bool
}

func requestsWithTimeout(filedAt, timeout astral.Time) map[string]requestTimes {
	return map[string]requestTimes{
		"contract": &ContractRequest{FiledAt: filedAt, Timeout: timeout},
		"expel":    &ExpelRequest{FiledAt: filedAt, Timeout: timeout},
	}
}

func TestValidTimeout(t *testing.T) {
	at := func(d time.Duration) astral.Time { return astral.Time(goldenFiledAt.Time().Add(d)) }

	for d, want := range map[time.Duration]bool{
		-RequestTimeout - 1:    false,
		-time.Second:           false,
		0:                      false,
		time.Nanosecond:        true,
		RequestTimeout / 2:     true,
		RequestTimeout - 1:     true,
		RequestTimeout:         true,
		RequestTimeout + 1:     false,
		2 * RequestTimeout:     false,
		time.Duration(1 << 62): false,
	} {
		if got := ValidRequestTimeout(goldenFiledAt, at(d)); got != want {
			t.Errorf("ValidRequestTimeout(+%v) = %v, want %v", d, got, want)
		}
		for kind, r := range requestsWithTimeout(goldenFiledAt, at(d)) {
			if got := r.ValidTimeout(); got != want {
				t.Errorf("%v request ValidTimeout(+%v) = %v, want %v", kind, d, got, want)
			}
		}
	}

	if !RequestDeadline(goldenFiledAt).Time().Equal(at(RequestTimeout).Time()) {
		t.Error("RequestDeadline is not FiledAt + RequestTimeout")
	}
	filer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	for kind, r := range map[string]requestTimes{
		"contract": NewContractRequest(filer, subject, nil),
		"expel":    NewExpelRequest(filer, subject),
	} {
		if !r.ValidTimeout() {
			t.Errorf("a new %v request has no valid timeout", kind)
		}
	}
}

func TestExpired(t *testing.T) {
	timeout := RequestDeadline(goldenFiledAt)
	for kind, r := range requestsWithTimeout(goldenFiledAt, timeout) {
		for d, want := range map[time.Duration]bool{
			-RequestTimeout:     false, // FiledAt
			-time.Nanosecond:    false,
			0:                   false, // Timeout itself is still open
			time.Nanosecond:     true,
			24 * RequestTimeout: true,
		} {
			now := timeout.Time().Add(d)
			if got := r.Expired(now); got != want {
				t.Errorf("%v request Expired(Timeout%+v) = %v, want %v", kind, d, got, want)
			}
		}
	}
}

func TestSignableTextShapes(t *testing.T) {
	cr, er := goldenContractRequest(t), goldenExpelRequest(t)

	// written by astral-go main cff1c5d1 for the golden requests
	for _, c := range []struct {
		obj  crypto.SignableTextObject
		want string
	}{
		{cr, goldenG + " requests permits (2) for " + golden2G + " until 2026-12-08 01:00:00"},
		{er, goldenG + " asks to expel " + golden2G + " until 2026-12-08 01:00:00"},
		{&ContractRequest{FiledBy: cr.FiledBy, Identity: cr.Identity, Timeout: cr.Timeout},
			goldenG + " requests permits (0) for " + golden2G + " until 2026-12-08 01:00:00"},
	} {
		if got := c.obj.SignableText(); got != c.want {
			t.Errorf("%T text:\n got %q\nwant %q", c.obj, got, c.want)
		}
	}

	// The text shows Timeout in UTC whatever zone it was set in.
	east := time.FixedZone("UTC+5", 5*3600)
	shifted := &ExpelRequest{FiledBy: er.FiledBy, Subject: er.Subject, Timeout: astral.Time(er.Timeout.Time().In(east))}
	if shifted.SignableText() != er.SignableText() {
		t.Errorf("text depends on the time zone: %q", shifted.SignableText())
	}

	// SignableHash is the hash of the object ID, so it covers every field.
	for _, obj := range []crypto.SignableTextObject{cr, er} {
		id, err := astral.ResolveObjectID(obj)
		if err != nil {
			t.Fatalf("object id: %v", err)
		}
		if !bytes.Equal(obj.SignableHash(), id.Hash[:]) {
			t.Errorf("%T SignableHash is not its object ID hash", obj)
		}
	}
}
