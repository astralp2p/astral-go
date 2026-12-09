package user

import (
	"bytes"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// swarmStateVectors is testdata/swarmstate_vectors.json: wire vectors the
// interim and main lines of astral-go share, so both encode SwarmState alike.
type swarmStateVectors struct {
	JoinRequest     joinRequestVector `json:"join_request"`
	RequestStatuses []struct {
		Value   string `json:"value"`
		Encoded string `json:"encoded"` // astral.EncodeBytes, hex
	} `json:"request_statuses"`
}

type joinRequestVector struct {
	Carrier      string    `json:"carrier"`
	Joiner       string    `json:"joiner"`
	Tier         string    `json:"tier"`
	FiledAt      time.Time `json:"filed_at"`
	Timeout      time.Time `json:"timeout"`
	Payload      string    `json:"payload"` // JoinRequest.WriteTo, hex
	SignableHash string    `json:"signable_hash"`
	SignableText string    `json:"signable_text"`
	CarrierSig   string    `json:"carrier_sig"` // DER by the carrier's key over signable_hash
	Signed       string    `json:"signed"`      // astral.EncodeBytes of the SignedJoinRequest, hex
	SignedID     string    `json:"signed_id"`   // the entry ID
}

func loadSwarmStateVectors(t *testing.T) *swarmStateVectors {
	t.Helper()
	b, err := os.ReadFile("testdata/swarmstate_vectors.json")
	if err != nil {
		t.Fatalf("read vectors: %v", err)
	}
	var v swarmStateVectors
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("parse vectors: %v", err)
	}
	return &v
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

// The body encodes, hashes and reads as the vector, and the carrier, not the
// joiner, signs it: the vector signature verifies under Signer only.
func TestGoldenJoinRequestEncoding(t *testing.T) {
	v := loadSwarmStateVectors(t).JoinRequest
	carrier, joiner := vectorIdentity(t, v.Carrier), vectorIdentity(t, v.Joiner)
	r := &JoinRequest{
		Joiner:  joiner,
		Carrier: carrier,
		Tier:    Tier(v.Tier),
		FiledAt: astral.Time(v.FiledAt),
		Timeout: astral.Time(v.Timeout),
	}

	var payload bytes.Buffer
	if _, err := r.WriteTo(&payload); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	if got := hex.EncodeToString(payload.Bytes()); got != v.Payload {
		t.Errorf("payload:\n got %v\nwant %v", got, v.Payload)
	}
	if got := hex.EncodeToString(r.SignableHash()); got != v.SignableHash {
		t.Errorf("SignableHash = %v; want %v", got, v.SignableHash)
	}
	if got := r.SignableText(); got != v.SignableText {
		t.Errorf("SignableText:\n got %q\nwant %q", got, v.SignableText)
	}

	if !r.Signer().IsEqual(carrier) {
		t.Fatalf("Signer = %v; want the carrier %v", r.Signer(), carrier)
	}
	sig := vectorHex(t, v.CarrierSig)
	for _, k := range []struct {
		name string
		key  *astral.Identity
		want bool
	}{{"carrier", carrier, true}, {"joiner", joiner, false}} {
		if got := ecdsa.VerifyASN1(k.key.PublicKey().ToECDSA(), r.SignableHash(), sig); got != k.want {
			t.Errorf("signature verifies under the %v key: %v; want %v", k.name, got, k.want)
		}
	}

	checkSignedJoinRequest(t, &SignedJoinRequest{
		JoinRequest: r,
		CarrierSig:  &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig},
	}, v)
}

// checkSignedJoinRequest checks that signed encodes to the vector's entry and
// entry ID, and that a reader that knows only the type name on the wire gets
// it back and writes the same bytes, with the signature named CarrierSig in
// JSON.
func checkSignedJoinRequest(t *testing.T, signed *SignedJoinRequest, v joinRequestVector) {
	t.Helper()
	b, err := astral.EncodeBytes(signed)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if got := hex.EncodeToString(b); got != v.Signed {
		t.Errorf("signed:\n got %v\nwant %v", got, v.Signed)
	}
	id, err := astral.ResolveObjectID(signed)
	if err != nil {
		t.Fatalf("entry ID: %v", err)
	}
	if id.String() != v.SignedID {
		t.Errorf("entry ID = %v; want %v", id, v.SignedID)
	}

	obj, _, err := astral.Decode(bytes.NewReader(vectorHex(t, v.Signed)))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	got, ok := obj.(*SignedJoinRequest)
	if !ok {
		t.Fatalf("decoded %T; want *SignedJoinRequest", obj)
	}
	if again, err := astral.EncodeBytes(got); err != nil || !bytes.Equal(again, b) {
		t.Errorf("the decoded entry encodes as %x, %v; want %x", again, err, b)
	}
	j, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !bytes.Contains(j, []byte(`"CarrierSig"`)) {
		t.Errorf("JSON lacks CarrierSig: %s", j)
	}
}

// The vectors list every RequestStatus, each encoded as its string8 word, so
// a status added, dropped or renamed on one line fails here.
func TestGoldenRequestStatusValues(t *testing.T) {
	declared := map[RequestStatus]bool{RequestOpen: true, RequestFulfilled: true, RequestExpired: true}
	seen := map[RequestStatus]bool{}
	for _, v := range loadSwarmStateVectors(t).RequestStatuses {
		s := RequestStatus(v.Value)
		if !declared[s] || !s.IsValid() || seen[s] {
			t.Errorf("%q is not a declared status, or is listed twice", v.Value)
		}
		seen[s] = true
		b, err := astral.EncodeBytes(&s)
		if err != nil {
			t.Fatalf("%v: encode: %v", s, err)
		}
		if got := hex.EncodeToString(b); got != v.Encoded {
			t.Errorf("%v encodes as %v; want %v", s, got, v.Encoded)
		}
		obj, _, err := astral.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%v: decode: %v", s, err)
		}
		if got, ok := obj.(*RequestStatus); !ok || *got != s {
			t.Errorf("decoded %#v; want %v", obj, s)
		}
		if j, err := json.Marshal(s); err != nil || string(j) != `"`+v.Value+`"` {
			t.Errorf("%v: JSON %s, %v", s, j, err)
		}
	}

	if len(seen) != len(declared) {
		t.Errorf("the vectors list %d of the %d declared statuses", len(seen), len(declared))
	}

	// the D5 statuses are gone
	for _, s := range []RequestStatus{"", "pending", "offered", "approved", "declined", "Open"} {
		if s.IsValid() {
			t.Errorf("%q is valid", s)
		}
	}
}
