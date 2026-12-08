package user

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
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

// The payload is the fields in order, each pointer behind a presence byte
// (00 nil, 01 set): Issuer and Subject as compressed keys, ExpelledAt as
// big-endian Unix nanoseconds, RequestID as big-endian Size and then Hash.
// SignableHash is SHA-256 over the stamp 41444330, the type name as a string8
// and the payload.
func TestExpulsionEncodingWithRequestIDGolden(t *testing.T) {
	const issuer = "031b84c5567b126440995d3ed5aaba0565d71e1834604819ff9c17f5e9d5dd078f"
	const subject = "024d4b6cd1361032ca9bd2aeb9d900aa4d45d9ead80ac9423374c451a7254d0766"
	const expelledAt = "17979cfe3d85cd15"
	head := "01" + issuer + "01" + subject + expelledAt

	for _, c := range []struct {
		name      string
		requestID *astral.ObjectID
		payload   string
		hash      string
	}{{
		name:      "set",
		requestID: vectorRequestID(),
		payload:   head + "01" + "0000000000000080" + "d33a2f5669e7deb08144d47bde97102bfff67b881b92dc4573124ca86fd06fd5",
		hash:      "0cbafe4ff2f83a6e023047cbfa7b7bf578edfe63024e52299ba20b025612672e",
	}, {
		name:    "nil",
		payload: head + "00",
		hash:    "f298878ad330e2eafd14ecc04c4fe83dc7e6bd0fd743fbac84364bf202382129",
	}} {
		e := vectorExpulsion(c.requestID)

		var buf bytes.Buffer
		if _, err := e.WriteTo(&buf); err != nil {
			t.Fatalf("%v: WriteTo: %v", c.name, err)
		}
		if got := hex.EncodeToString(buf.Bytes()); got != c.payload {
			t.Errorf("%v: payload = %v; want %v", c.name, got, c.payload)
		}
		if got := hex.EncodeToString(e.SignableHash()); got != c.hash {
			t.Errorf("%v: SignableHash = %v; want %v", c.name, got, c.hash)
		}
	}
}

// SignableText leaves RequestID out, so the text a signer reads stays as it was.
func TestExpulsionTextUnchanged(t *testing.T) {
	const want = "031b84c5567b126440995d3ed5aaba0565d71e1834604819ff9c17f5e9d5dd078f" +
		" expels 024d4b6cd1361032ca9bd2aeb9d900aa4d45d9ead80ac9423374c451a7254d0766 from the swarm"

	for _, requestID := range []*astral.ObjectID{nil, vectorRequestID()} {
		if got := vectorExpulsion(requestID).SignableText(); got != want {
			t.Errorf("RequestID %v: SignableText = %q; want %q", requestID, got, want)
		}
	}
}

// A Coldcard signs a message of at most 240 ASCII bytes. The message is not
// the bare text: astrald mod/crypto (formatSignableText) signs
// "[<commitment>] <text>", where the commitment is 20 base64 characters.
// Identities print at one fixed width, set or zero, so these inputs are the
// longest the text takes.
func TestExpulsionTextIsASCIIWithin240Bytes(t *testing.T) {
	for name, e := range map[string]*Expulsion{
		"vector": vectorExpulsion(vectorRequestID()),
		"zero":   {Issuer: &astral.Identity{}, Subject: &astral.Identity{}},
	} {
		text := e.SignableText()
		if n := len("[") + 20 + len("] ") + len(text); n > 240 {
			t.Errorf("%v: signed message is %d bytes; want at most 240: %q", name, n, text)
		}
		if i := strings.IndexFunc(text, func(r rune) bool { return r > 0x7f }); i >= 0 {
			t.Errorf("%v: SignableText has a non-ASCII byte at %d: %q", name, i, text)
		}
	}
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
