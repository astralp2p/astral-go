package user

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// vectorJoinRequest is the request of the vectors: the key of seed 1 carries
// the key of seed 2 as a trusted member, filed at timeWithNanos.
func vectorJoinRequest() *JoinRequest {
	_, carrier := vectorKey(1)
	_, joiner := vectorKey(2)
	filed := timeWithNanos()
	return &JoinRequest{
		Joiner:  joiner,
		Carrier: carrier,
		Tier:    TierTrusted,
		FiledAt: astral.Time(filed),
		Timeout: astral.Time(filed.Add(time.Hour)),
	}
}

// The carrier signs SignableHash: its signature verifies under Signer, and the
// joiner's does not.
func TestJoinRequestSignerIsCarrier(t *testing.T) {
	carrierKey, _ := vectorKey(1)
	joinerKey, _ := vectorKey(2)
	r := vectorJoinRequest()

	if !r.Signer().IsEqual(r.Carrier) {
		t.Fatalf("Signer = %v; want the carrier %v", r.Signer(), r.Carrier)
	}

	pub := r.Signer().PublicKey().ToECDSA()
	for _, c := range []struct {
		name     string
		key      *ecdsa.PrivateKey
		verifies bool
	}{
		{"carrier", carrierKey.ToECDSA(), true},
		{"joiner", joinerKey.ToECDSA(), false},
	} {
		sig, err := ecdsa.SignASN1(rand.Reader, c.key, r.SignableHash())
		if err != nil {
			t.Fatalf("%v: SignASN1: %v", c.name, err)
		}
		signed := &SignedJoinRequest{JoinRequest: r, CarrierSig: &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig}}
		if got := ecdsa.VerifyASN1(pub, signed.SignableHash(), signed.Signature().Data); got != c.verifies {
			t.Errorf("%v signature verifies under Signer: %v; want %v", c.name, got, c.verifies)
		}
	}
}

// Identities print as 66 hex characters and times as 19 bytes, so the widest
// valid tier sets the longest text: 196 bytes. A tier outside Tiers prints as
// "invalid" whatever its length.
func TestJoinTextWithin196Bytes(t *testing.T) {
	r := vectorJoinRequest()
	const want = "031b84c5567b126440995d3ed5aaba0565d71e1834604819ff9c17f5e9d5dd078f" +
		" carries 024d4b6cd1361032ca9bd2aeb9d900aa4d45d9ead80ac9423374c451a7254d0766" +
		" to join as trusted until 2023-11-14 23:13:20"
	if got := r.SignableText(); got != want {
		t.Fatalf("SignableText = %q; want %q", got, want)
	}

	widest := *r
	widest.Tier = TierPrivilegedMember
	widest.Timeout = astral.Time(time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC))
	if n := len(widest.SignableText()); n != 196 {
		t.Errorf("widest text is %d bytes; want 196: %q", n, widest.SignableText())
	}

	invalid := widest
	invalid.Tier = Tier(strings.Repeat("x", 255))
	text := invalid.SignableText()
	if !strings.Contains(text, " to join as invalid until ") || len(text) > 196 {
		t.Errorf("an invalid tier prints as %q", text)
	}
}

// The body encodes as on astral-go main cff1c5d1: the fields in order, each
// pointer behind a presence byte, Tier as a string8, times as big-endian Unix
// nanoseconds. The hex was produced there with the same vector.
func TestJoinRequestEncodingMatchesMainGolden(t *testing.T) {
	const payload = "01024d4b6cd1361032ca9bd2aeb9d900aa4d45d9ead80ac9423374c451a7254d0766" +
		"01031b84c5567b126440995d3ed5aaba0565d71e1834604819ff9c17f5e9d5dd078f" +
		"0774727573746564" + "17979cfe3d85cd15" + "1797a0446e3e6d15"
	const hash = "5b6385f935274bee364b13c33449d1f95d818e20dfd9d15f15ce72cd5ae2298f"

	var buf bytes.Buffer
	if _, err := vectorJoinRequest().WriteTo(&buf); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	if got := hex.EncodeToString(buf.Bytes()); got != payload {
		t.Errorf("payload = %v; want %v", got, payload)
	}
	if got := hex.EncodeToString(vectorJoinRequest().SignableHash()); got != hash {
		t.Errorf("SignableHash = %v; want %v", got, hash)
	}
}

// A reader that knows only the type name on the wire gets the signed request
// back, in binary and in JSON, where the signature is named CarrierSig.
func TestSignedJoinRequestDecodesByTypeName(t *testing.T) {
	sent := &SignedJoinRequest{
		JoinRequest: vectorJoinRequest(),
		CarrierSig:  &crypto.Signature{Scheme: crypto.SchemeASN1, Data: astral.Bytes16("dummy-signature-bytes")},
	}

	data, err := astral.EncodeBytes(sent)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	obj, _, err := astral.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	got, ok := obj.(*SignedJoinRequest)
	if !ok {
		t.Fatalf("decoded %T; want *SignedJoinRequest", obj)
	}
	assertSameSignedJoinRequest(t, sent, got)

	j, err := json.Marshal(sent)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !bytes.Contains(j, []byte(`"CarrierSig"`)) {
		t.Errorf("JSON lacks CarrierSig: %s", j)
	}
	js, ok := astral.New(sent.ObjectType()).(*SignedJoinRequest)
	if !ok {
		t.Fatalf("%v is not registered", sent.ObjectType())
	}
	if err := json.Unmarshal(j, js); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	assertSameSignedJoinRequest(t, sent, js)
}

func assertSameSignedJoinRequest(t *testing.T, want, got *SignedJoinRequest) {
	t.Helper()
	if got.IsNil() {
		t.Fatal("decoded request has no body")
	}
	if !got.Joiner.IsEqual(want.Joiner) || !got.Carrier.IsEqual(want.Carrier) || got.Tier != want.Tier {
		t.Errorf("parties or tier changed: got %+v", got.JoinRequest)
	}
	if !bytes.Equal(got.SignableHash(), want.SignableHash()) {
		t.Error("signable hash changed")
	}
	if got.CarrierSig == nil || !bytes.Equal(got.CarrierSig.Data, want.CarrierSig.Data) {
		t.Errorf("CarrierSig = %v; want %v", got.CarrierSig, want.CarrierSig)
	}
}
