package user

import (
	"fmt"
	"io"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// RequestTimeout is both the default and the maximum time a request stays
// answerable: Timeout is at most FiledAt + RequestTimeout.
const RequestTimeout = time.Hour

// RequestDeadline returns the default Timeout of a request filed at filedAt.
func RequestDeadline(filedAt astral.Time) astral.Time {
	return astral.Time(filedAt.Time().Add(RequestTimeout))
}

// ValidRequestTimeout reports whether timeout is after filedAt and at most
// RequestTimeout after it.
func ValidRequestTimeout(filedAt, timeout astral.Time) bool {
	d := timeout.Time().Sub(filedAt.Time())
	return d > 0 && d <= RequestTimeout
}

// signableTime is the fixed 19-byte time every signable line ends with.
func signableTime(t astral.Time) string { return t.Time().Format("2006-01-02 15:04:05") }

// signableHash is the hash a key signs for obj: the hash of its object ID.
func signableHash(obj astral.Object) []byte {
	id, err := astral.ResolveObjectID(obj)
	if err != nil {
		return nil
	}
	return id.Hash[:]
}

// ContractRequest asks for permits for Identity, e.g. an app FiledBy hosts.
// FiledBy signs it. A Privileged node answers it with an Approval or a
// Decline; the result is an auth.SignedContract whose RequestID names the
// request.
type ContractRequest struct {
	FiledBy  *astral.Identity
	Identity *astral.Identity
	Permits  []*auth.Permit
	FiledAt  astral.Time
	Timeout  astral.Time // at most FiledAt + RequestTimeout
}

var _ crypto.SignableTextObject = &ContractRequest{}

// NewContractRequest returns a request filed now, with the default Timeout.
func NewContractRequest(filedBy, identity *astral.Identity, permits []*auth.Permit) *ContractRequest {
	now := astral.Now()
	return &ContractRequest{
		FiledBy:  filedBy,
		Identity: identity,
		Permits:  permits,
		FiledAt:  now,
		Timeout:  RequestDeadline(now),
	}
}

func (ContractRequest) ObjectType() string { return "mod.user.contract_request" }

func (r ContractRequest) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&r).WriteTo(w) }
func (r *ContractRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r ContractRequest) MarshalJSON() ([]byte, error)  { return astral.Objectify(&r).MarshalJSON() }
func (r *ContractRequest) UnmarshalJSON(b []byte) error { return astral.Objectify(r).UnmarshalJSON(b) }

func (r *ContractRequest) SignableHash() []byte { return signableHash(r) }

// SignableText: <filed by> requests permits (<n>) for <identity> until <timeout>
func (r *ContractRequest) SignableText() string {
	return contractRequestText(r, len(r.Permits))
}

func contractRequestText(r *ContractRequest, permits int) string {
	return fmt.Sprintf("%s requests permits (%d) for %s until %s",
		r.FiledBy.String(), permits, r.Identity.String(), signableTime(r.Timeout))
}

// Signer returns the identity whose signature the request carries.
func (r *ContractRequest) Signer() *astral.Identity { return r.FiledBy }

// ValidTimeout reports whether Timeout is within RequestTimeout of FiledAt.
func (r *ContractRequest) ValidTimeout() bool { return ValidRequestTimeout(r.FiledAt, r.Timeout) }

// Expired reports whether now is past Timeout.
func (r *ContractRequest) Expired(now time.Time) bool { return now.After(r.Timeout.Time()) }

// SignedContractRequest is the SwarmState form of a ContractRequest.
type SignedContractRequest struct {
	*ContractRequest
	FiledBySig *crypto.Signature
}

func (SignedContractRequest) ObjectType() string { return "mod.user.signed_contract_request" }

func (r SignedContractRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *SignedContractRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r SignedContractRequest) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *SignedContractRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *SignedContractRequest) Signature() *crypto.Signature { return r.FiledBySig }

// IsNil guards against both a nil receiver and an embedded nil body.
func (r *SignedContractRequest) IsNil() bool { return r == nil || r.ContractRequest == nil }

// ExpelRequest asks for Subject to be expelled. FiledBy, a Trusted or
// Privileged member, signs it. The user key carries it out with an Expulsion.
type ExpelRequest struct {
	FiledBy *astral.Identity
	Subject *astral.Identity
	FiledAt astral.Time
	Timeout astral.Time // at most FiledAt + RequestTimeout
}

var _ crypto.SignableTextObject = &ExpelRequest{}

// NewExpelRequest returns a request filed now, with the default Timeout.
func NewExpelRequest(filedBy, subject *astral.Identity) *ExpelRequest {
	now := astral.Now()
	return &ExpelRequest{FiledBy: filedBy, Subject: subject, FiledAt: now, Timeout: RequestDeadline(now)}
}

func (ExpelRequest) ObjectType() string { return "mod.user.expel_request" }

func (r ExpelRequest) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&r).WriteTo(w) }
func (r *ExpelRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r ExpelRequest) MarshalJSON() ([]byte, error)  { return astral.Objectify(&r).MarshalJSON() }
func (r *ExpelRequest) UnmarshalJSON(b []byte) error { return astral.Objectify(r).UnmarshalJSON(b) }

func (r *ExpelRequest) SignableHash() []byte { return signableHash(r) }

// SignableText: <filed by> asks to expel <subject> until <timeout>
func (r *ExpelRequest) SignableText() string {
	return fmt.Sprintf("%s asks to expel %s until %s",
		r.FiledBy.String(), r.Subject.String(), signableTime(r.Timeout))
}

func (r *ExpelRequest) Signer() *astral.Identity { return r.FiledBy }

func (r *ExpelRequest) ValidTimeout() bool { return ValidRequestTimeout(r.FiledAt, r.Timeout) }

func (r *ExpelRequest) Expired(now time.Time) bool { return now.After(r.Timeout.Time()) }

// SignedExpelRequest is the SwarmState form of an ExpelRequest.
type SignedExpelRequest struct {
	*ExpelRequest
	FiledBySig *crypto.Signature
}

func (SignedExpelRequest) ObjectType() string { return "mod.user.signed_expel_request" }

func (r SignedExpelRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *SignedExpelRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r SignedExpelRequest) MarshalJSON() ([]byte, error) { return astral.Objectify(&r).MarshalJSON() }
func (r *SignedExpelRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *SignedExpelRequest) Signature() *crypto.Signature { return r.FiledBySig }

func (r *SignedExpelRequest) IsNil() bool { return r == nil || r.ExpelRequest == nil }

func init() {
	astral.MustAdd(
		&ContractRequest{}, &SignedContractRequest{},
		&ExpelRequest{}, &SignedExpelRequest{},
	)
}
