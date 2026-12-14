package apphost

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// CustomVerdict is how a CustomRequestResult closes its request.
type CustomVerdict astral.String8

const (
	CustomApproved CustomVerdict = "approved" // AnswerID names a user.SignedApproval
	CustomDeclined CustomVerdict = "declined" // AnswerID names a user.SignedDecline
)

// IsValid reports whether v is one of the declared verdicts.
func (v CustomVerdict) IsValid() bool { return v == CustomApproved || v == CustomDeclined }

func (v CustomVerdict) String() string { return string(v) }

// --- codec: the enum encodes as its string8 word, as user.RequestStatus ---

func (*CustomVerdict) ObjectType() string                  { return "mod.apphost.custom_verdict" }
func (*CustomVerdict) UnderlyingPrimitive() string         { return "string8" }
func (v CustomVerdict) WriteTo(w io.Writer) (int64, error) { return astral.String8(v).WriteTo(w) }
func (v *CustomVerdict) ReadFrom(r io.Reader) (int64, error) {
	return (*astral.String8)(v).ReadFrom(r)
}
func (v CustomVerdict) MarshalJSON() ([]byte, error)  { return json.Marshal(string(v)) }
func (v *CustomVerdict) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, (*string)(v)) }

// CustomRequestResult closes the CustomRequest RequestID with the answer
// AnswerID: an authorized approval or decline the host acted on. Host, the
// request's FiledBy, signs it, and it is the request's result, so the request
// reads as fulfilled. The host writes it only before the request's Timeout,
// and delivers it to the app.
type CustomRequestResult struct {
	Host      *astral.Identity // signer; the request's FiledBy
	RequestID *astral.ObjectID // entry ID of the SignedCustomRequest
	AnswerID  *astral.ObjectID // entry ID of the user.SignedApproval or user.SignedDecline acted on
	Verdict   CustomVerdict    // matches the type of the entry AnswerID names
}

var _ crypto.SignableTextObject = &CustomRequestResult{}

func (CustomRequestResult) ObjectType() string { return "mod.apphost.custom_request_result" }

func (r CustomRequestResult) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *CustomRequestResult) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r CustomRequestResult) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *CustomRequestResult) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *CustomRequestResult) SignableHash() []byte { return signableHash(r) }

// SignableText: <host> closes request <request id> as <verdict>
//
// A verdict other than the declared two shows as "invalid". AnswerID stays
// out; the commitment mod/crypto prefixes binds it.
func (r *CustomRequestResult) SignableText() string {
	verdict := "invalid"
	if r.Verdict.IsValid() {
		verdict = r.Verdict.String()
	}
	return fmt.Sprintf("%s closes request %s as %s",
		r.Host.String(), signableObjectID(r.RequestID), verdict)
}

// Signer returns the identity whose signature the result carries: the host.
func (r *CustomRequestResult) Signer() *astral.Identity { return r.Host }

// SignedCustomRequestResult is the SwarmState form of a CustomRequestResult.
type SignedCustomRequestResult struct {
	*CustomRequestResult
	HostSig *crypto.Signature
}

func (SignedCustomRequestResult) ObjectType() string {
	return "mod.apphost.signed_custom_request_result"
}

func (r SignedCustomRequestResult) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *SignedCustomRequestResult) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r SignedCustomRequestResult) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *SignedCustomRequestResult) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *SignedCustomRequestResult) Signature() *crypto.Signature { return r.HostSig }

// IsNil guards against both a nil receiver and an embedded nil body.
func (r *SignedCustomRequestResult) IsNil() bool {
	return r == nil || r.CustomRequestResult == nil
}

// signableObjectID renders id in at most 69 bytes ("data1" and 64 zbase32
// characters), as in api/user; a nil id renders as "none".
func signableObjectID(id *astral.ObjectID) string {
	if id == nil {
		return "none"
	}
	return id.String()
}

func init() {
	var verdict CustomVerdict
	astral.MustAdd(&verdict, &CustomRequestResult{}, &SignedCustomRequestResult{})
}
