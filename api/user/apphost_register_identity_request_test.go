package user

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/sha256"
	"reflect"
	"strings"
	"testing"
	"time"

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
	return &SignedApphostRegisterIdentityRequest{ApphostRegisterIdentityRequest: r, FiledBySig: signHash(t, priv, r)}
}

// widestApphostRegisterRequest has the widest inputs of the signable text:
// Name and Origin hold 255 bytes, none of them ASCII, and stay out of it.
func widestApphostRegisterRequest(filedBy *astral.Identity, timeout astral.Time) *ApphostRegisterIdentityRequest {
	widest := astral.String8(strings.Repeat("\xff", 255))
	return &ApphostRegisterIdentityRequest{FiledBy: filedBy, Name: widest, Origin: widest, Timeout: timeout}
}

// The signature verifies against FiledBy, the request's Signer, after a round
// trip through the wire. It fails for any other key, and once any signed
// field changes, the display fields included.
func TestSignedRequestVerifiesFiledBy(t *testing.T) {
	data, err := astral.EncodeBytes(signedApphostRegisterRequest(t, vectorApphostRegisterRequest()))
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded := func(t *testing.T) *SignedApphostRegisterIdentityRequest {
		t.Helper()
		got, err := astral.DecodeAs[*SignedApphostRegisterIdentityRequest](data)
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		return got
	}
	verifies := func(r *SignedApphostRegisterIdentityRequest, by *astral.Identity) bool {
		return ecdsa.VerifyASN1(by.PublicKey().ToECDSA(), r.SignableHash(), r.Signature().Data)
	}

	got := decoded(t)
	if !got.Signer().IsEqual(got.FiledBy) {
		t.Fatalf("Signer = %v; want FiledBy %v", got.Signer(), got.FiledBy)
	}
	if !verifies(got, got.Signer()) {
		t.Fatal("decoded request does not verify against FiledBy")
	}
	if _, other := vectorKey(2); verifies(got, other) {
		t.Error("request verifies against a key other than FiledBy")
	}

	_, filer := vectorKey(1)
	otherHash := sha256.Sum256([]byte("another nonce"))
	for _, tc := range []struct {
		field  string
		mutate func(r *ApphostRegisterIdentityRequest)
	}{
		{"FiledBy", func(r *ApphostRegisterIdentityRequest) { _, r.FiledBy = vectorKey(2) }},
		{"Name", func(r *ApphostRegisterIdentityRequest) { r.Name = "other" }},
		{"Origin", func(r *ApphostRegisterIdentityRequest) { r.Origin = "https://other.example" }},
		{"RegistrantHash", func(r *ApphostRegisterIdentityRequest) { r.RegistrantHash = otherHash[:] }},
		{"RequestsVFS", func(r *ApphostRegisterIdentityRequest) { r.RequestsVFS = !r.RequestsVFS }},
		{"RequestsEvaluator", func(r *ApphostRegisterIdentityRequest) { r.RequestsEvaluator = !r.RequestsEvaluator }},
		{"FiledAt", func(r *ApphostRegisterIdentityRequest) { r.FiledAt = astral.Time(r.FiledAt.Time().Add(time.Second)) }},
		{"Timeout", func(r *ApphostRegisterIdentityRequest) { r.Timeout = astral.Time(r.Timeout.Time().Add(-time.Second)) }},
	} {
		t.Run(tc.field, func(t *testing.T) {
			r := decoded(t)
			tc.mutate(r.ApphostRegisterIdentityRequest)
			// why the filer's key: Signer returns the mutated FiledBy, and
			// the signature must stop verifying for the key that made it.
			if verifies(r, filer) {
				t.Errorf("request with another %v still verifies", tc.field)
			}
		})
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

// A request is answerable until Timeout, which may lie at most RequestTimeout
// after FiledAt, as for the other requests.
func TestApphostRegisterIdentityRequestValidTimeoutAndExpired(t *testing.T) {
	r := vectorApphostRegisterRequest()
	filed := r.FiledAt.Time()

	for name, tc := range map[string]struct {
		timeout time.Time
		valid   bool
	}{
		"default deadline": {filed.Add(RequestTimeout), true},
		"shorter":          {filed.Add(time.Minute), true},
		"beyond the cap":   {filed.Add(RequestTimeout + time.Nanosecond), false},
		"at FiledAt":       {filed, false},
		"before FiledAt":   {filed.Add(-time.Second), false},
	} {
		r.Timeout = astral.Time(tc.timeout)
		if got := r.ValidTimeout(); got != tc.valid {
			t.Errorf("%v: ValidTimeout = %v; want %v", name, got, tc.valid)
		}
	}

	r.Timeout = RequestDeadline(r.FiledAt)
	timeout := r.Timeout.Time()
	for name, tc := range map[string]struct {
		now     time.Time
		expired bool
	}{
		"just filed":    {filed, false},
		"at Timeout":    {timeout, false},
		"after Timeout": {timeout.Add(time.Nanosecond), true},
		"long after":    {timeout.Add(24 * time.Hour), true},
	} {
		if got := r.Expired(tc.now); got != tc.expired {
			t.Errorf("%v: Expired = %v; want %v", name, got, tc.expired)
		}
	}
}
