package apphost

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// registerIdentityRequestVectors is
// testdata/register_identity_request_vectors.json. Its about key names where
// each field comes from, the key of each identity and how the signature is
// made.
type registerIdentityRequestVectors struct {
	RegisterIdentityRequest registerIdentityRequestVector `json:"register_identity_request"`
}

type registerIdentityRequestVector struct {
	FiledBy           string    `json:"filed_by"`
	Name              string    `json:"name"`
	Origin            string    `json:"origin"`
	RegistrantNonce   string    `json:"registrant_nonce"`
	RegistrantHash    string    `json:"registrant_hash"` // SHA-256 of registrant_nonce
	RequestsVFS       bool      `json:"requests_vfs"`
	RequestsEvaluator bool      `json:"requests_evaluator"`
	Attachments       string    `json:"attachments"` // object ID
	FiledAt           time.Time `json:"filed_at"`
	Timeout           time.Time `json:"timeout"`
	Payload           string    `json:"payload"` // RegisterIdentityRequest.WriteTo, hex
	SignableHash      string    `json:"signable_hash"`
	SignableText      string    `json:"signable_text"`
	FiledBySig        string    `json:"filed_by_sig"` // DER by the filer's key over signable_hash
	Signed            string    `json:"signed"`       // astral.EncodeBytes of the signed request, hex
	SignedID          string    `json:"signed_id"`    // the entry ID, which the host's hosted_app contract names
}

func loadRegisterIdentityRequestVector(t *testing.T) registerIdentityRequestVector {
	t.Helper()
	b, err := os.ReadFile("testdata/register_identity_request_vectors.json")
	if err != nil {
		t.Fatalf("read vectors: %v", err)
	}
	var v registerIdentityRequestVectors
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("parse vectors: %v", err)
	}
	return v.RegisterIdentityRequest
}

func vectorIdentity(t *testing.T, s string) *astral.Identity {
	t.Helper()
	id, err := astral.ParseIdentity(s)
	if err != nil {
		t.Fatalf("identity %v: %v", s, err)
	}
	return id
}

func vectorHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("hex %v: %v", s, err)
	}
	return b
}

// checkSignable checks that obj writes the payload, hashes and reads as the
// vector.
func checkSignable(t *testing.T, obj crypto.SignableTextObject, payload, hash, text string) {
	t.Helper()
	var buf bytes.Buffer
	if _, err := obj.WriteTo(&buf); err != nil {
		t.Fatalf("%v: WriteTo: %v", obj.ObjectType(), err)
	}
	if got := hex.EncodeToString(buf.Bytes()); got != payload {
		t.Errorf("%v payload:\n got %v\nwant %v", obj.ObjectType(), got, payload)
	}
	if got := hex.EncodeToString(obj.SignableHash()); got != hash {
		t.Errorf("%v SignableHash = %v; want %v", obj.ObjectType(), got, hash)
	}
	if got := obj.SignableText(); got != text {
		t.Errorf("%v SignableText:\n got %q\nwant %q", obj.ObjectType(), got, text)
	}
}

// checkSignature checks that sig, a vector signature over hash, verifies
// under the key of signer and not under the key of other.
func checkSignature(t *testing.T, hash, sig []byte, signer, other *astral.Identity) {
	t.Helper()
	if !ecdsa.VerifyASN1(signer.PublicKey().ToECDSA(), hash, sig) {
		t.Errorf("the signature does not verify under the signer's key %v", signer)
	}
	if ecdsa.VerifyASN1(other.PublicKey().ToECDSA(), hash, sig) {
		t.Errorf("the signature verifies under %v, a key other than the signer's", other)
	}
}

// checkEncoding checks that obj encodes to the vector bytes and ID, and that a
// reader that knows only the type name on the wire gets an object of the same
// type back that writes the same bytes. It returns that object.
func checkEncoding(t *testing.T, obj astral.Object, encoded, id string) astral.Object {
	t.Helper()
	b, err := astral.EncodeBytes(obj)
	if err != nil {
		t.Fatalf("%v: encode: %v", obj.ObjectType(), err)
	}
	if got := hex.EncodeToString(b); got != encoded {
		t.Errorf("%v encoding:\n got %v\nwant %v", obj.ObjectType(), got, encoded)
	}
	gotID, err := astral.ResolveObjectID(obj)
	if err != nil {
		t.Fatalf("%v: ID: %v", obj.ObjectType(), err)
	}
	if gotID.String() != id {
		t.Errorf("%v ID = %v; want %v", obj.ObjectType(), gotID, id)
	}

	decoded, _, err := astral.Decode(bytes.NewReader(vectorHex(t, encoded)))
	if err != nil {
		t.Fatalf("%v: decode: %v", obj.ObjectType(), err)
	}
	if decoded.ObjectType() != obj.ObjectType() {
		t.Fatalf("decoded %v; want %v", decoded.ObjectType(), obj.ObjectType())
	}
	if again, err := astral.EncodeBytes(decoded); err != nil || !bytes.Equal(again, b) {
		t.Errorf("the decoded %v encodes as %x, %v; want %x", obj.ObjectType(), again, err, b)
	}
	return decoded
}

// The register request writes, hashes and reads as the vector, its
// RegistrantHash is the SHA-256 of the registrant's nonce, and the vector
// signature verifies under FiledBy, its Signer, only. The signed request
// encodes to the vector entry and entry ID.
//
// The payload is the fields in order: FiledBy behind a presence byte (01) as
// a compressed key, Name and Origin as string8, RegistrantHash as bytes8,
// RequestsVFS and RequestsEvaluator as one byte each, Attachments behind a
// presence byte (01) as an object ID, FiledAt and Timeout as
// big-endian Unix nanoseconds. SignableHash is SHA-256 over the stamp
// 41444330, the type name as a string8 and the payload.
func TestGoldenRegisterIdentityRequest(t *testing.T) {
	v := loadRegisterIdentityRequestVector(t)
	nonceHash := sha256.Sum256([]byte(v.RegistrantNonce))
	if got := hex.EncodeToString(nonceHash[:]); got != v.RegistrantHash {
		t.Fatalf("SHA-256 of the nonce = %v; want %v", got, v.RegistrantHash)
	}
	attachments, err := astral.ParseID(v.Attachments)
	if err != nil {
		t.Fatalf("attachments %v: %v", v.Attachments, err)
	}
	r := &RegisterIdentityRequest{
		FiledBy:           vectorIdentity(t, v.FiledBy),
		Name:              astral.String8(v.Name),
		Origin:            astral.String8(v.Origin),
		RegistrantHash:    vectorHex(t, v.RegistrantHash),
		RequestsVFS:       astral.Bool(v.RequestsVFS),
		RequestsEvaluator: astral.Bool(v.RequestsEvaluator),
		Attachments:       attachments,
		FiledAt:           astral.Time(v.FiledAt),
		Timeout:           astral.Time(v.Timeout),
	}
	checkSignable(t, r, v.Payload, v.SignableHash, v.SignableText)

	sig := vectorHex(t, v.FiledBySig)
	_, other := vectorKey(2)
	checkSignature(t, r.SignableHash(), sig, r.Signer(), other)
	checkEncoding(t, &SignedRegisterIdentityRequest{
		RegisterIdentityRequest: r,
		FiledBySig:              &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig},
	}, v.Signed, v.SignedID)
}
