package user

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// timeWithNanos is a fixed instant carrying sub-second precision, used to prove
// ExpelledAt survives encode/decode and the DB column without losing nanoseconds
// (astral.Time encodes as UnixNano, so the signature commits to that precision).
func timeWithNanos() time.Time {
	return time.Unix(1700000000, 123456789).UTC()
}

// sampleSignedExpulsion builds a SignedExpulsion with a dummy (non-cryptographic)
// signature, sufficient for exercising encode/decode and hashing.
func sampleSignedExpulsion() *SignedExpulsion {
	return &SignedExpulsion{
		Expulsion: &Expulsion{
			Issuer:     astral.GenerateIdentity(),
			Subject:    astral.GenerateIdentity(),
			ExpelledAt: astral.Time(timeWithNanos()),
			RequestID:  vectorRequestID(),
		},
		IssuerSig: &crypto.Signature{
			Scheme: crypto.SchemeASN1,
			Data:   astral.Bytes16("dummy-signature-bytes"),
		},
	}
}

func TestExpulsion_BinaryRoundTrip(t *testing.T) {
	orig := sampleSignedExpulsion()

	data, err := astral.EncodeBytes(orig)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	got, err := astral.DecodeAs[*SignedExpulsion](data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	assertSignedEqual(t, orig, got)
}

func TestExpulsion_JSONRoundTrip(t *testing.T) {
	orig := sampleSignedExpulsion()

	data, err := orig.MarshalJSON()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got SignedExpulsion
	if err := got.UnmarshalJSON(data); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	assertSignedEqual(t, orig, &got)
}

// TestExpulsion_Registered confirms both objects are registered with astral so
// they can be decoded by type from the wire.
func TestExpulsion_Registered(t *testing.T) {
	for _, typ := range []string{"mod.user.expulsion", "mod.user.signed_expulsion"} {
		if obj := astral.New(typ); obj == nil {
			t.Fatalf("type %q not registered", typ)
		}
	}
}

func TestSignedExpulsion_IsNil(t *testing.T) {
	var nilPtr *SignedExpulsion
	if !nilPtr.IsNil() {
		t.Fatal("nil receiver should report IsNil")
	}
	if !(&SignedExpulsion{}).IsNil() {
		t.Fatal("embedded nil *Expulsion should report IsNil")
	}
	if sampleSignedExpulsion().IsNil() {
		t.Fatal("fully populated value should not report IsNil")
	}
}

func assertSignedEqual(t *testing.T, want, got *SignedExpulsion) {
	t.Helper()

	if !got.Issuer.IsEqual(want.Issuer) {
		t.Errorf("issuer mismatch: got %v want %v", got.Issuer, want.Issuer)
	}
	if !got.Subject.IsEqual(want.Subject) {
		t.Errorf("subject mismatch: got %v want %v", got.Subject, want.Subject)
	}
	if !got.ExpelledAt.Time().Equal(want.ExpelledAt.Time()) {
		t.Errorf("expelledAt mismatch: got %v want %v", got.ExpelledAt.Time(), want.ExpelledAt.Time())
	}
	if !sameID(got.RequestID, want.RequestID) {
		t.Errorf("requestID mismatch: got %v want %v", got.RequestID, want.RequestID)
	}
	if got.IssuerSig.Scheme != want.IssuerSig.Scheme {
		t.Errorf("sig scheme mismatch: got %v want %v", got.IssuerSig.Scheme, want.IssuerSig.Scheme)
	}
	if !bytes.Equal(got.IssuerSig.Data, want.IssuerSig.Data) {
		t.Errorf("sig data mismatch")
	}
	// The signature commits to SignableHash, so a stable hash across the round
	// trip is what guarantees the rebuilt object still verifies.
	if !bytes.Equal(got.SignableHash(), want.SignableHash()) {
		t.Errorf("signable hash changed across round trip")
	}
}

// vectorKey returns a deterministic key pair derived from seed, so the vectors
// below are the same on every run and in every implementation.
func vectorKey(seed byte) (*secp256k1.PrivateKey, *astral.Identity) {
	priv := secp256k1.PrivKeyFromBytes(bytes.Repeat([]byte{seed}, 32))
	return priv, astral.IdentityFromPubKey(priv.PubKey())
}

// vectorRequestID stands in for the entry ID of a stored signed expel request.
func vectorRequestID() *astral.ObjectID {
	return &astral.ObjectID{Size: 128, Hash: sha256.Sum256([]byte("expel request"))}
}

// vectorExpulsion is the expulsion of the vectors: the key of seed 1 expels the
// key of seed 2 at timeWithNanos, answering requestID.
func vectorExpulsion(requestID *astral.ObjectID) *Expulsion {
	_, issuer := vectorKey(1)
	_, subject := vectorKey(2)
	return &Expulsion{
		Issuer:     issuer,
		Subject:    subject,
		ExpelledAt: astral.Time(timeWithNanos()),
		RequestID:  requestID,
	}
}

func sameID(a, b *astral.ObjectID) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// The issuer signs SignableHash, so the signature covers RequestID: it verifies
// after a round trip through the wire and fails once RequestID changes.
func TestSignedExpulsionVerifiesWithRequestID(t *testing.T) {
	priv, _ := vectorKey(1)
	e := vectorExpulsion(vectorRequestID())

	sig, err := ecdsa.SignASN1(rand.Reader, priv.ToECDSA(), e.SignableHash())
	if err != nil {
		t.Fatalf("SignASN1: %v", err)
	}
	signed := &SignedExpulsion{
		Expulsion: e,
		IssuerSig: &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig},
	}

	data, err := astral.EncodeBytes(signed)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	got, err := astral.DecodeAs[*SignedExpulsion](data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	pub := got.Issuer.PublicKey().ToECDSA()
	if !ecdsa.VerifyASN1(pub, got.SignableHash(), got.IssuerSig.Data) {
		t.Fatal("decoded expulsion does not verify")
	}

	got.RequestID = &astral.ObjectID{Size: 128, Hash: sha256.Sum256([]byte("another request"))}
	if ecdsa.VerifyASN1(pub, got.SignableHash(), got.IssuerSig.Data) {
		t.Error("expulsion with another RequestID still verifies")
	}
}

// An expulsion encoded before RequestID existed is the payload of a nil
// RequestID without its last byte, the presence byte of RequestID.
func TestExpulsionOldLayoutDoesNotDecode(t *testing.T) {
	var buf bytes.Buffer
	if _, err := vectorExpulsion(nil).WriteTo(&buf); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	old := buf.Bytes()[:buf.Len()-1]

	var got Expulsion
	if _, err := got.ReadFrom(bytes.NewReader(old)); err == nil {
		t.Fatal("an expulsion encoded without RequestID decodes")
	}
}

// A reader that knows only the type name on the wire gets the RequestID back.
func TestExpulsionDecodesByTypeName(t *testing.T) {
	for _, requestID := range []*astral.ObjectID{nil, vectorRequestID()} {
		data, err := astral.EncodeBytes(vectorExpulsion(requestID))
		if err != nil {
			t.Fatalf("encode: %v", err)
		}

		obj, _, err := astral.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		got, ok := obj.(*Expulsion)
		if !ok {
			t.Fatalf("decoded %T; want *Expulsion", obj)
		}
		if !sameID(got.RequestID, requestID) {
			t.Errorf("RequestID = %v; want %v", got.RequestID, requestID)
		}
	}
}
