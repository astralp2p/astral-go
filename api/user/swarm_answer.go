package user

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// Approval answers the request RequestID with yes. Issuer signs it. It answers
// every request kind except a JoinRequest, whose yes is the user key's
// signature on the membership (join decision 2a).
//
// An Approval is a trace and a trigger, and it grants nothing: the node that
// produces the request's result acts on it, the result counts without it, and
// an Approval and a Decline of the same request both stay. Nodes cannot tell
// when an answer was signed, so answering nodes do not sign answers to an
// expired request. The answer action of the request's kind, such as
// ApproveContractRequestAction, says who may approve it.
//
// note: the layout is astral-go main's, so the bytes encode as there.
type Approval struct {
	Issuer *astral.Identity
	// RequestID is the entry ID of the stored signed request it answers, not
	// the ID of the request body.
	RequestID *astral.ObjectID
}

var _ crypto.SignableTextObject = &Approval{}

func NewApproval(issuer *astral.Identity, requestID *astral.ObjectID) *Approval {
	return &Approval{Issuer: issuer, RequestID: requestID}
}

func (Approval) ObjectType() string { return "mod.user.approval" }

func (a Approval) WriteTo(w io.Writer) (int64, error)     { return astral.Objectify(&a).WriteTo(w) }
func (a *Approval) ReadFrom(src io.Reader) (int64, error) { return astral.Objectify(a).ReadFrom(src) }

func (a Approval) MarshalJSON() ([]byte, error)  { return astral.Objectify(&a).MarshalJSON() }
func (a *Approval) UnmarshalJSON(b []byte) error { return astral.Objectify(a).UnmarshalJSON(b) }

func (a *Approval) SignableHash() []byte {
	id, err := astral.ResolveObjectID(a)
	if err != nil {
		return nil
	}
	return id.Hash[:]
}

// SignableText: <issuer> approves request <request id>
func (a *Approval) SignableText() string {
	return fmt.Sprintf("%s approves request %s", a.Issuer.String(), signableObjectID(a.RequestID))
}

func (a *Approval) Signer() *astral.Identity { return a.Issuer }

// SignedApproval is the SwarmState form of an Approval.
type SignedApproval struct {
	*Approval
	IssuerSig *crypto.Signature
}

func (SignedApproval) ObjectType() string { return "mod.user.signed_approval" }

func (a SignedApproval) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&a).WriteTo(w) }
func (a *SignedApproval) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(src)
}

func (a SignedApproval) MarshalJSON() ([]byte, error)  { return astral.Objectify(&a).MarshalJSON() }
func (a *SignedApproval) UnmarshalJSON(b []byte) error { return astral.Objectify(a).UnmarshalJSON(b) }

func (a *SignedApproval) Signature() *crypto.Signature { return a.IssuerSig }

// IsNil guards against both a nil receiver and an embedded nil body.
func (a *SignedApproval) IsNil() bool { return a == nil || a.Approval == nil }

// Decline answers the request RequestID with no. Issuer signs it. It answers
// every request kind, a JoinRequest included.
//
// A Decline is a trace, not a lock, and it grants nothing: a result for the
// same request still counts after it, and a contract both parties signed keeps
// its authority.
//
// note: the layout is astral-go main's, so the bytes encode as there.
type Decline struct {
	Issuer *astral.Identity
	// RequestID is the entry ID of the stored signed request, as in Approval.
	RequestID *astral.ObjectID
}

var _ crypto.SignableTextObject = &Decline{}

func NewDecline(issuer *astral.Identity, requestID *astral.ObjectID) *Decline {
	return &Decline{Issuer: issuer, RequestID: requestID}
}

func (Decline) ObjectType() string { return "mod.user.decline" }

func (d Decline) WriteTo(w io.Writer) (int64, error)     { return astral.Objectify(&d).WriteTo(w) }
func (d *Decline) ReadFrom(src io.Reader) (int64, error) { return astral.Objectify(d).ReadFrom(src) }

func (d Decline) MarshalJSON() ([]byte, error)  { return astral.Objectify(&d).MarshalJSON() }
func (d *Decline) UnmarshalJSON(b []byte) error { return astral.Objectify(d).UnmarshalJSON(b) }

func (d *Decline) SignableHash() []byte {
	id, err := astral.ResolveObjectID(d)
	if err != nil {
		return nil
	}
	return id.Hash[:]
}

// SignableText: <issuer> declines request <request id>
func (d *Decline) SignableText() string {
	return fmt.Sprintf("%s declines request %s", d.Issuer.String(), signableObjectID(d.RequestID))
}

func (d *Decline) Signer() *astral.Identity { return d.Issuer }

// SignedDecline is the SwarmState form of a Decline.
type SignedDecline struct {
	*Decline
	IssuerSig *crypto.Signature
}

func (SignedDecline) ObjectType() string { return "mod.user.signed_decline" }

func (d SignedDecline) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&d).WriteTo(w) }
func (d *SignedDecline) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(d).ReadFrom(src)
}

func (d SignedDecline) MarshalJSON() ([]byte, error)  { return astral.Objectify(&d).MarshalJSON() }
func (d *SignedDecline) UnmarshalJSON(b []byte) error { return astral.Objectify(d).UnmarshalJSON(b) }

func (d *SignedDecline) Signature() *crypto.Signature { return d.IssuerSig }

// IsNil guards against both a nil receiver and an embedded nil body.
func (d *SignedDecline) IsNil() bool { return d == nil || d.Decline == nil }

// signableObjectID renders id in at most 69 bytes ("data1" and 64 zbase32
// characters); a nil id renders as "none".
func signableObjectID(id *astral.ObjectID) string {
	if id == nil {
		return "none"
	}
	return id.String()
}

// RequestStatus is a request's status, derived from SwarmState and never
// stored. It is information only, shown beside the request's Approvals and
// Declines, which do not change it. Precedence: fulfilled, expired, open.
//
// why fulfilled first: a result counts on its own, so a contract both parties
// signed before the timeout shows even when it arrives after it.
type RequestStatus astral.String8

const (
	RequestOpen      RequestStatus = "open"      // no result yet and the timeout has not passed
	RequestFulfilled RequestStatus = "fulfilled" // a result names the request: a contract with both signatures, or an Expulsion
	RequestExpired   RequestStatus = "expired"   // the timeout has passed with no result
)

// IsValid reports whether s is one of the declared statuses.
func (s RequestStatus) IsValid() bool {
	return s == RequestOpen || s == RequestFulfilled || s == RequestExpired
}

func (s RequestStatus) String() string { return string(s) }

func (*RequestStatus) ObjectType() string                  { return "mod.user.request_status" }
func (*RequestStatus) UnderlyingPrimitive() string         { return "string8" }
func (s RequestStatus) WriteTo(w io.Writer) (int64, error) { return astral.String8(s).WriteTo(w) }
func (s *RequestStatus) ReadFrom(r io.Reader) (int64, error) {
	return (*astral.String8)(s).ReadFrom(r)
}
func (s RequestStatus) MarshalJSON() ([]byte, error)  { return json.Marshal(string(s)) }
func (s *RequestStatus) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, (*string)(s)) }

func init() {
	var status RequestStatus
	astral.MustAdd(&Approval{}, &SignedApproval{}, &Decline{}, &SignedDecline{}, &status)
}
