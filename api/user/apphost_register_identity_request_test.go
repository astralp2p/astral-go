package user

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// vectorApphostRegisterRequest is the request of the vectors: the key of seed
// 1 hosts the web app "notes", whose registrant passed the nonce
// "registrant nonce" and asked for a VFS but not to evaluate it, filed at
// timeWithNanos and answerable for an hour.
func vectorApphostRegisterRequest() *ApphostRegisterIdentityRequest {
	_, host := vectorKey(1)
	hash := sha256.Sum256([]byte("registrant nonce"))
	return &ApphostRegisterIdentityRequest{
		FiledBy:           host,
		Name:              "notes",
		Origin:            "https://notes.example",
		RegistrantHash:    hash[:],
		RequestsVFS:       true,
		RequestsEvaluator: false,
		FiledAt:           astral.Time(timeWithNanos()),
		Timeout:           astral.Time(timeWithNanos().Add(time.Hour)),
	}
}

// signedApphostRegisterRequest signs r with the key of seed 1, the key of its
// vector filer.
func signedApphostRegisterRequest(t *testing.T, r *ApphostRegisterIdentityRequest) *SignedApphostRegisterIdentityRequest {
	t.Helper()
	priv, _ := vectorKey(1)
	sig, err := ecdsa.SignASN1(rand.Reader, priv.ToECDSA(), r.SignableHash())
	if err != nil {
		t.Fatalf("SignASN1: %v", err)
	}
	return &SignedApphostRegisterIdentityRequest{
		ApphostRegisterIdentityRequest: r,
		FiledBySig:                     &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig},
	}
}

// widestApphostRegisterRequest has the widest inputs of the signable text:
// Name and Origin hold 255 bytes, none of them ASCII, and stay out of it.
func widestApphostRegisterRequest(filedBy *astral.Identity, timeout astral.Time) *ApphostRegisterIdentityRequest {
	widest := astral.String8(strings.Repeat("\xff", 255))
	return &ApphostRegisterIdentityRequest{FiledBy: filedBy, Name: widest, Origin: widest, Timeout: timeout}
}

// The payload is the fields in order: FiledBy behind a presence byte (01) as a
// compressed key, Name and Origin as string8, RegistrantHash as bytes8,
// RequestsVFS and RequestsEvaluator as one byte each, FiledAt and Timeout as
// big-endian Unix nanoseconds. SignableHash is SHA-256 over the stamp
// 41444330, the type name as a string8 and the payload.
func TestRegisterRequestEncoding(t *testing.T) {
	const (
		filedBy        = "01" + "031b84c5567b126440995d3ed5aaba0565d71e1834604819ff9c17f5e9d5dd078f"
		name           = "05" + "6e6f746573"
		origin         = "15" + "68747470733a2f2f6e6f7465732e6578616d706c65"
		registrantHash = "20" + "5ef4ae060571c6ad5dbf0743bc9ee24e28b2bbc5a6c4972b4b9d77a7b861bb2a"
		asks           = "01" + "00"
		times          = "17979cfe3d85cd15" + "1797a0446e3e6d15"
		payload        = filedBy + name + origin + registrantHash + asks + times
		hash           = "8d488ab189a58c89141e37b2a5c3b1c899132c5f55721ea241ce1b57be68808f"
		text           = "031b84c5567b126440995d3ed5aaba0565d71e1834604819ff9c17f5e9d5dd078f" +
			" asks to register an app until 2023-11-14 23:13:20"
	)
	r := vectorApphostRegisterRequest()

	var buf bytes.Buffer
	if _, err := r.WriteTo(&buf); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	if got := hex.EncodeToString(buf.Bytes()); got != payload {
		t.Errorf("payload = %v; want %v", got, payload)
	}
	if got := hex.EncodeToString(r.SignableHash()); got != hash {
		t.Errorf("SignableHash = %v; want %v", got, hash)
	}
	if got := r.SignableText(); got != text {
		t.Errorf("SignableText = %q; want %q", got, text)
	}

	signed := signedApphostRegisterRequest(t, r)
	data, err := astral.EncodeBytes(signed)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	fromBinary, err := astral.DecodeAs[*SignedApphostRegisterIdentityRequest](data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	js, err := signed.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	var fromJSON SignedApphostRegisterIdentityRequest
	if err := fromJSON.UnmarshalJSON(js); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	for codec, got := range map[string]*SignedApphostRegisterIdentityRequest{"binary": fromBinary, "json": &fromJSON} {
		again, err := astral.EncodeBytes(got)
		if err != nil {
			t.Fatalf("%v: encode again: %v", codec, err)
		}
		if !bytes.Equal(again, data) {
			t.Errorf("%v: round trip changed the bytes:\n got %x\nwant %x", codec, again, data)
		}
	}
}

// The signature verifies against FiledBy, the request's Signer, after a round
// trip through the wire. It fails for any other key, and once a display field
// changes.
func TestSignedRequestVerifiesFiledBy(t *testing.T) {
	data, err := astral.EncodeBytes(signedApphostRegisterRequest(t, vectorApphostRegisterRequest()))
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	got, err := astral.DecodeAs[*SignedApphostRegisterIdentityRequest](data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !got.Signer().IsEqual(got.FiledBy) {
		t.Fatalf("Signer = %v; want FiledBy %v", got.Signer(), got.FiledBy)
	}

	verifies := func(by *astral.Identity) bool {
		return ecdsa.VerifyASN1(by.PublicKey().ToECDSA(), got.SignableHash(), got.Signature().Data)
	}
	if !verifies(got.Signer()) {
		t.Fatal("decoded request does not verify against FiledBy")
	}
	if _, other := vectorKey(2); verifies(other) {
		t.Error("request verifies against a key other than FiledBy")
	}
	got.Origin = "https://other.example"
	if verifies(got.Signer()) {
		t.Error("request with another Origin still verifies")
	}
}

// A reader that knows only the type name on the wire gets both forms back.
func TestApphostRegisterIdentityRequestDecodesByTypeName(t *testing.T) {
	signed := signedApphostRegisterRequest(t, vectorApphostRegisterRequest())
	for _, obj := range []astral.Object{signed.ApphostRegisterIdentityRequest, signed} {
		data, err := astral.EncodeBytes(obj)
		if err != nil {
			t.Fatalf("%v: encode: %v", obj.ObjectType(), err)
		}
		got, _, err := astral.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%v: decode: %v", obj.ObjectType(), err)
		}
		if reflect.TypeOf(got) != reflect.TypeOf(obj) {
			t.Fatalf("decoded %T; want %T", got, obj)
		}
		again, err := astral.EncodeBytes(got)
		if err != nil {
			t.Fatalf("%v: encode again: %v", obj.ObjectType(), err)
		}
		if !bytes.Equal(again, data) {
			t.Errorf("%v: decoded object encodes to other bytes", obj.ObjectType())
		}
	}
}

func TestSignedApphostRegisterIdentityRequestIsNil(t *testing.T) {
	var nilPtr *SignedApphostRegisterIdentityRequest
	if !nilPtr.IsNil() || !(&SignedApphostRegisterIdentityRequest{}).IsNil() {
		t.Error("a nil receiver or a nil body does not report IsNil")
	}
	if signedApphostRegisterRequest(t, vectorApphostRegisterRequest()).IsNil() {
		t.Error("a signed request reports IsNil")
	}
}

// The approver judges Name and Origin, and the host binds a re-attach to
// RegistrantHash, so all three reach a reader in both encodings: a web app's,
// and a local IPC app's with no origin and no nonce.
func TestRegisterRequestCarriesOriginNameAndRegistrantHash(t *testing.T) {
	local := vectorApphostRegisterRequest()
	local.Name, local.Origin, local.RegistrantHash = "cli", "", nil

	for name, want := range map[string]*ApphostRegisterIdentityRequest{
		"web":   vectorApphostRegisterRequest(),
		"local": local,
	} {
		data, err := astral.EncodeBytes(want)
		if err != nil {
			t.Fatalf("%v: encode: %v", name, err)
		}
		fromBinary, err := astral.DecodeAs[*ApphostRegisterIdentityRequest](data)
		if err != nil {
			t.Fatalf("%v: decode: %v", name, err)
		}
		js, err := want.MarshalJSON()
		if err != nil {
			t.Fatalf("%v: MarshalJSON: %v", name, err)
		}
		var fromJSON ApphostRegisterIdentityRequest
		if err := fromJSON.UnmarshalJSON(js); err != nil {
			t.Fatalf("%v: UnmarshalJSON: %v", name, err)
		}

		for codec, got := range map[string]*ApphostRegisterIdentityRequest{"binary": fromBinary, "json": &fromJSON} {
			if got.Name != want.Name || got.Origin != want.Origin {
				t.Errorf("%v %v: Name, Origin = %q, %q; want %q, %q",
					name, codec, got.Name, got.Origin, want.Name, want.Origin)
			}
			if !bytes.Equal(got.RegistrantHash, want.RegistrantHash) {
				t.Errorf("%v %v: RegistrantHash = %x; want %x", name, codec, got.RegistrantHash, want.RegistrantHash)
			}
		}
	}
}
