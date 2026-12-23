package apphost

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// The helpers below copy those of the api/user tests.
//
// why: the api/user tests are in package user, and api/apphost imports
// api/user, so they cannot import the registration types or share helpers.

// vectorKey returns a deterministic key pair derived from seed, so the vectors
// are the same on every run and in every implementation.
func vectorKey(seed byte) (*secp256k1.PrivateKey, *astral.Identity) {
	priv := secp256k1.PrivKeyFromBytes(bytes.Repeat([]byte{seed}, 32))
	return priv, astral.IdentityFromPubKey(priv.PubKey())
}

// timeWithNanos is a fixed instant carrying sub-second precision.
func timeWithNanos() time.Time {
	return time.Unix(1700000000, 123456789).UTC()
}

func signHash(t *testing.T, priv *secp256k1.PrivateKey, obj crypto.SignableObject) *crypto.Signature {
	t.Helper()
	sig, err := ecdsa.SignASN1(rand.Reader, priv.ToECDSA(), obj.SignableHash())
	if err != nil {
		t.Fatalf("SignASN1: %v", err)
	}
	return &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig}
}

// vectorRegisterIdentityRequest is the request of the vector: the key of seed
// 1 hosts the web app "notes", whose registrant passed the nonce
// "registrant nonce", asked for a VFS but not to evaluate it and attached the
// object with the bytes "attachments", filed at timeWithNanos and answerable for
// an hour.
func vectorRegisterIdentityRequest() *RegisterIdentityRequest {
	_, host := vectorKey(1)
	hash := sha256.Sum256([]byte("registrant nonce"))
	return &RegisterIdentityRequest{
		FiledBy:           host,
		Name:              "notes",
		Origin:            "https://notes.example",
		RegistrantHash:    hash[:],
		RequestsVFS:       true,
		RequestsEvaluator: false,
		Attachments:       vectorAttachments(),
		FiledAt:           astral.Time(timeWithNanos()),
		Timeout:           astral.Time(timeWithNanos().Add(time.Hour)),
	}
}

// vectorAttachments is the ID of the object with the bytes "attachments".
func vectorAttachments() *astral.ObjectID {
	data := []byte("attachments")
	return &astral.ObjectID{Size: uint64(len(data)), Hash: sha256.Sum256(data)}
}

// signedRegisterIdentityRequest signs r with the key of seed 1, the key of its
// vector filer.
func signedRegisterIdentityRequest(t *testing.T, r *RegisterIdentityRequest) *SignedRegisterIdentityRequest {
	t.Helper()
	priv, _ := vectorKey(1)
	return &SignedRegisterIdentityRequest{RegisterIdentityRequest: r, FiledBySig: signHash(t, priv, r)}
}

// The signature verifies against FiledBy, the request's Signer, after a round
// trip through the wire. It fails for any other key, and once any signed
// field changes, the display fields included.
func TestSignedRegisterIdentityRequestVerifiesFiledBy(t *testing.T) {
	data, err := astral.EncodeBytes(signedRegisterIdentityRequest(t, vectorRegisterIdentityRequest()))
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded := func(t *testing.T) *SignedRegisterIdentityRequest {
		t.Helper()
		got, err := astral.DecodeAs[*SignedRegisterIdentityRequest](data)
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		return got
	}
	verifies := func(r *SignedRegisterIdentityRequest, by *astral.Identity) bool {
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
		mutate func(r *RegisterIdentityRequest)
	}{
		{"FiledBy", func(r *RegisterIdentityRequest) { _, r.FiledBy = vectorKey(2) }},
		{"Name", func(r *RegisterIdentityRequest) { r.Name = "other" }},
		{"Origin", func(r *RegisterIdentityRequest) { r.Origin = "https://other.example" }},
		{"RegistrantHash", func(r *RegisterIdentityRequest) { r.RegistrantHash = otherHash[:] }},
		{"RequestsVFS", func(r *RegisterIdentityRequest) { r.RequestsVFS = !r.RequestsVFS }},
		{"RequestsEvaluator", func(r *RegisterIdentityRequest) { r.RequestsEvaluator = !r.RequestsEvaluator }},
		{"Attachments", func(r *RegisterIdentityRequest) { r.Attachments = nil }},
		{"FiledAt", func(r *RegisterIdentityRequest) { r.FiledAt = astral.Time(r.FiledAt.Time().Add(time.Second)) }},
		{"Timeout", func(r *RegisterIdentityRequest) { r.Timeout = astral.Time(r.Timeout.Time().Add(-time.Second)) }},
	} {
		t.Run(tc.field, func(t *testing.T) {
			r := decoded(t)
			tc.mutate(r.RegisterIdentityRequest)
			// why the filer's key: Signer returns the mutated FiledBy, and
			// the signature must stop verifying for the key that made it.
			if verifies(r, filer) {
				t.Errorf("request with another %v still verifies", tc.field)
			}
		})
	}
}

// TestRegisterIdentityRequestDecodesByTypeName pins the type names, and shows
// that a reader that knows only the type name on the wire gets both forms
// back. In JSON, the signed form names its body RegisterIdentityRequest.
func TestRegisterIdentityRequestDecodesByTypeName(t *testing.T) {
	signed := signedRegisterIdentityRequest(t, vectorRegisterIdentityRequest())
	for want, obj := range map[string]astral.Object{
		"mod.apphost.register_identity_request":        signed.RegisterIdentityRequest,
		"mod.apphost.signed_register_identity_request": signed,
	} {
		if obj.ObjectType() != want {
			t.Fatalf("%T is %v; want %v", obj, obj.ObjectType(), want)
		}
		data, err := astral.EncodeBytes(obj)
		if err != nil {
			t.Fatalf("%v: encode: %v", want, err)
		}
		got, _, err := astral.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%v: decode: %v", want, err)
		}
		if reflect.TypeOf(got) != reflect.TypeOf(obj) {
			t.Fatalf("decoded %T; want %T", got, obj)
		}
		again, err := astral.EncodeBytes(got)
		if err != nil {
			t.Fatalf("%v: encode again: %v", want, err)
		}
		if !bytes.Equal(again, data) {
			t.Errorf("%v: decoded object encodes to other bytes", want)
		}
	}

	j, err := json.Marshal(signed)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !bytes.Contains(j, []byte(`"RegisterIdentityRequest"`)) {
		t.Errorf("JSON lacks RegisterIdentityRequest: %s", j)
	}
}

// The registration types left api/user under new names. No blueprint is left
// under the old names, so an entry or a permit that names one does not decode.
func TestOldRegistrationTypeNamesDoNotDecode(t *testing.T) {
	signed := signedRegisterIdentityRequest(t, vectorRegisterIdentityRequest())
	_, actor := vectorKey(1)
	for old, obj := range map[string]astral.Object{
		"mod.user.apphost_register_identity_request":        signed.RegisterIdentityRequest,
		"mod.user.signed_apphost_register_identity_request": signed,
		"mod.user.approve_app_registration_action":          sampleApproveAppRegistration(actor),
	} {
		if made := astral.New(old); made != nil {
			t.Errorf("%v makes a %T", old, made)
		}

		var body bytes.Buffer
		if _, err := obj.WriteTo(&body); err != nil {
			t.Fatalf("%v: WriteTo: %v", old, err)
		}
		// the old encoding is the old name as a string8, then the same body
		data := append([]byte{byte(len(old))}, old...)
		data = append(data, body.Bytes()...)
		if got, _, err := astral.Decode(bytes.NewReader(data)); !errors.Is(err, astral.ErrBlueprintNotFound) {
			t.Errorf("%v decodes as %T, %v; want ErrBlueprintNotFound", old, got, err)
		}
	}
}

func TestSignedRegisterIdentityRequestIsNil(t *testing.T) {
	var nilPtr *SignedRegisterIdentityRequest
	if !nilPtr.IsNil() || !(&SignedRegisterIdentityRequest{}).IsNil() {
		t.Error("a nil receiver or a nil body does not report IsNil")
	}
	if signedRegisterIdentityRequest(t, vectorRegisterIdentityRequest()).IsNil() {
		t.Error("a signed request reports IsNil")
	}
}

// The approver judges Name, Origin and Attachments, and the host binds a
// re-attach to RegistrantHash, so all four reach a reader in both encodings: a web app's,
// and a local IPC app's with no origin, no nonce and no attachments.
func TestRegisterIdentityRequestCarriesOriginNameAndRegistrantHash(t *testing.T) {
	local := vectorRegisterIdentityRequest()
	local.Name, local.Origin, local.RegistrantHash, local.Attachments = "cli", "", nil, nil

	for name, want := range map[string]*RegisterIdentityRequest{
		"web":   vectorRegisterIdentityRequest(),
		"local": local,
	} {
		data, err := astral.EncodeBytes(want)
		if err != nil {
			t.Fatalf("%v: encode: %v", name, err)
		}
		fromBinary, err := astral.DecodeAs[*RegisterIdentityRequest](data)
		if err != nil {
			t.Fatalf("%v: decode: %v", name, err)
		}
		js, err := want.MarshalJSON()
		if err != nil {
			t.Fatalf("%v: MarshalJSON: %v", name, err)
		}
		var fromJSON RegisterIdentityRequest
		if err := fromJSON.UnmarshalJSON(js); err != nil {
			t.Fatalf("%v: UnmarshalJSON: %v", name, err)
		}

		for codec, got := range map[string]*RegisterIdentityRequest{"binary": fromBinary, "json": &fromJSON} {
			if got.Name != want.Name || got.Origin != want.Origin {
				t.Errorf("%v %v: Name, Origin = %q, %q; want %q, %q",
					name, codec, got.Name, got.Origin, want.Name, want.Origin)
			}
			if !bytes.Equal(got.RegistrantHash, want.RegistrantHash) {
				t.Errorf("%v %v: RegistrantHash = %x; want %x", name, codec, got.RegistrantHash, want.RegistrantHash)
			}
			if !reflect.DeepEqual(got.Attachments, want.Attachments) {
				t.Errorf("%v %v: Attachments = %v; want %v", name, codec, got.Attachments, want.Attachments)
			}
		}
	}
}

// A request is answerable until Timeout, which may lie at most
// user.RequestTimeout after FiledAt, as for the requests of api/user.
func TestRegisterIdentityRequestValidTimeoutAndExpired(t *testing.T) {
	r := vectorRegisterIdentityRequest()
	filed := r.FiledAt.Time()

	for name, tc := range map[string]struct {
		timeout time.Time
		valid   bool
	}{
		"default deadline": {filed.Add(user.RequestTimeout), true},
		"shorter":          {filed.Add(time.Minute), true},
		"beyond the cap":   {filed.Add(user.RequestTimeout + time.Nanosecond), false},
		"at FiledAt":       {filed, false},
		"before FiledAt":   {filed.Add(-time.Second), false},
	} {
		r.Timeout = astral.Time(tc.timeout)
		if got := r.ValidTimeout(); got != tc.valid {
			t.Errorf("%v: ValidTimeout = %v; want %v", name, got, tc.valid)
		}
	}

	r.Timeout = user.RequestDeadline(r.FiledAt)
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

// signableLine is the text a text signer such as a Coldcard signs: the 15-byte
// commitment in base64, then SignableText (astrald mod/crypto formatSignableText).
func signableLine(t *testing.T, obj crypto.SignableTextObject, text string) string {
	t.Helper()
	hash := obj.SignableHash()
	if len(hash) < 15 {
		t.Fatalf("%T: no signable hash", obj)
	}
	return "[" + base64.StdEncoding.EncodeToString(hash[0:15]) + "] " + text
}

// worstIdentity renders like every identity, as 66 hex characters.
func worstIdentity() *astral.Identity { return astral.GenerateIdentity() }

// worstTime is the latest astral.Time (UnixNano in 64 bits).
var worstTime = astral.Time(time.Unix(0, math.MaxInt64))

// The worst case of the signable line fits a Coldcard: Name and Origin hold
// 255 bytes, none of them ASCII, and stay out of the text.
func TestRegisterIdentityRequestSignableTextWorstCase(t *testing.T) {
	widest := astral.String8(strings.Repeat("\xff", 255))
	r := &RegisterIdentityRequest{FiledBy: worstIdentity(), Name: widest, Origin: widest, Timeout: worstTime}

	line := signableLine(t, r, r.SignableText())
	if len(line) > 240 {
		t.Errorf("%d bytes, over 240: %q", len(line), line)
	}
	for i := 0; i < len(line); i++ {
		if line[i] < 0x20 || line[i] > 0x7e {
			t.Errorf("byte %d is not printable ASCII: %q", i, line)
			break
		}
	}
	t.Logf("%3d bytes  %s", len(line), line)
}
