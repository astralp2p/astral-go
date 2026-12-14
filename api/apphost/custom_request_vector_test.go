package apphost

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// customRequestVectors is testdata/custom_request_vectors.json. Its about key
// names where each field comes from, the key of each identity and how the
// signatures are made.
type customRequestVectors struct {
	CustomRequest       customRequestVector       `json:"custom_request"`
	CustomRequestResult customRequestResultVector `json:"custom_request_result"`
}

type customRequestVector struct {
	FiledBy        string    `json:"filed_by"`
	App            string    `json:"app"`
	Approver       string    `json:"approver"`
	DisplayText    string    `json:"display_text"`
	RequestPayload string    `json:"request_payload"` // the request's Payload field, hex
	FiledAt        time.Time `json:"filed_at"`
	Timeout        time.Time `json:"timeout"`
	Payload        string    `json:"payload"` // CustomRequest.WriteTo, hex
	SignableHash   string    `json:"signable_hash"`
	SignableText   string    `json:"signable_text"`
	FiledBySig     string    `json:"filed_by_sig"` // DER by the host's key over signable_hash
	Signed         string    `json:"signed"`       // astral.EncodeBytes of the signed request, hex
	SignedID       string    `json:"signed_id"`    // the entry ID, which the result names
}

type customRequestResultVector struct {
	Host         string `json:"host"`
	RequestID    string `json:"request_id"` // the request vector's signed_id
	AnswerID     string `json:"answer_id"`
	Verdict      string `json:"verdict"`
	Payload      string `json:"payload"` // CustomRequestResult.WriteTo, hex
	SignableHash string `json:"signable_hash"`
	SignableText string `json:"signable_text"`
	HostSig      string `json:"host_sig"` // DER by the host's key over signable_hash
	Signed       string `json:"signed"`   // astral.EncodeBytes of the signed result, hex
	SignedID     string `json:"signed_id"`
}

func loadCustomRequestVectors(t *testing.T) customRequestVectors {
	t.Helper()
	b, err := os.ReadFile("testdata/custom_request_vectors.json")
	if err != nil {
		t.Fatalf("read vectors: %v", err)
	}
	var v customRequestVectors
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("parse vectors: %v", err)
	}
	return v
}

func vectorObjectID(t *testing.T, s string) *astral.ObjectID {
	t.Helper()
	id, err := astral.ParseID(s)
	if err != nil {
		t.Fatalf("object ID %v: %v", s, err)
	}
	return id
}

// The app request writes, hashes and reads as the vector, and the vector
// signature verifies under FiledBy, its Signer, only. The signed request
// encodes to the vector entry and entry ID, and is a valid body.
//
// The payload is the fields in order: FiledBy and App each behind a presence
// byte (01) as a compressed key, Approver and DisplayText as string8, Payload
// as bytes16, FiledAt and Timeout as big-endian Unix nanoseconds.
// SignableHash is SHA-256 over the stamp 41444330, the type name as a string8
// and the payload.
func TestGoldenCustomRequest(t *testing.T) {
	v := loadCustomRequestVectors(t).CustomRequest
	r := &CustomRequest{
		FiledBy:     vectorIdentity(t, v.FiledBy),
		App:         vectorIdentity(t, v.App),
		Approver:    ApproverLevel(v.Approver),
		DisplayText: astral.String8(v.DisplayText),
		Payload:     vectorHex(t, v.RequestPayload),
		FiledAt:     astral.Time(v.FiledAt),
		Timeout:     astral.Time(v.Timeout),
	}
	if !r.ValidBody() {
		t.Fatal("the vector request is not a valid body")
	}
	checkSignable(t, r, v.Payload, v.SignableHash, v.SignableText)

	sig := vectorHex(t, v.FiledBySig)
	checkSignature(t, r.SignableHash(), sig, r.Signer(), r.App)
	decoded := checkEncoding(t, &SignedCustomRequest{
		CustomRequest: r,
		FiledBySig:    &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig},
	}, v.Signed, v.SignedID)
	if got, ok := decoded.(*SignedCustomRequest); !ok || got.Approver != ApproverManageSwarm {
		t.Fatalf("decoded %#v; want a signed request at manage_swarm", decoded)
	}
}

// The result writes, hashes and reads as the vector, names the request
// vector's entry ID, and its signature verifies under Host only.
//
// The payload is Host behind a presence byte as a compressed key, RequestID
// and AnswerID each behind a presence byte as a big-endian size and the
// 32-byte hash, and Verdict as string8.
func TestGoldenCustomRequestResult(t *testing.T) {
	vs := loadCustomRequestVectors(t)
	v := vs.CustomRequestResult
	if v.RequestID != vs.CustomRequest.SignedID {
		t.Fatalf("the result names %v; want the request's entry ID %v", v.RequestID, vs.CustomRequest.SignedID)
	}
	r := &CustomRequestResult{
		Host:      vectorIdentity(t, v.Host),
		RequestID: vectorObjectID(t, v.RequestID),
		AnswerID:  vectorObjectID(t, v.AnswerID),
		Verdict:   CustomVerdict(v.Verdict),
	}
	checkSignable(t, r, v.Payload, v.SignableHash, v.SignableText)

	sig := vectorHex(t, v.HostSig)
	_, other := vectorKey(2)
	checkSignature(t, r.SignableHash(), sig, r.Signer(), other)
	checkEncoding(t, &SignedCustomRequestResult{
		CustomRequestResult: r,
		HostSig:             &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig},
	}, v.Signed, v.SignedID)
}
