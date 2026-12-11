package user

import (
	"fmt"
	"io"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// ApphostRegisterIdentityRequest asks for a new app identity on the node
// FiledBy. apphost.register files it for the app that calls, and FiledBy signs
// it, because the app has no identity yet. A Privileged node or the host
// approves it, as auth allows. The host then mints the app's identity, and the
// app's RelayFor contract to the host names the entry ID of the
// SignedApphostRegisterIdentityRequest as RequestID.
//
// Name and Origin are display fields for the approver. The host copies them
// from the call and verifies neither: Name is the app's own claim, and Origin
// is the caller's web origin, empty for local IPC.
//
// note: the fields are proposed defaults; the design names the request, not
// its fields.
type ApphostRegisterIdentityRequest struct {
	FiledBy *astral.Identity
	Name    astral.String8
	Origin  astral.String8

	// RegistrantHash is the SHA-256 of the nonce the registrant passed to
	// apphost.register, and empty when it passed none. A later call that
	// presents the same nonce re-attaches to this request. A call without a
	// nonce never re-attaches.
	//
	// The nonce is at least 128 random bits. The node refuses a nonce under
	// 26 characters; rand.Text gives 26 base32 characters.
	//
	// why: every member reads the request, and whoever knows the nonce takes
	// the app's token, so the request holds only the hash.
	RegistrantHash astral.Bytes8

	// RequestsVFS and RequestsEvaluator are the asks of the call's
	// apphost.RegisterRequest, with its defaults resolved by its RequestsVFS
	// and RequestsEvaluator methods.
	RequestsVFS       astral.Bool
	RequestsEvaluator astral.Bool

	FiledAt astral.Time
	Timeout astral.Time // answerable until then, at most an hour after FiledAt
}

var _ crypto.SignableTextObject = &ApphostRegisterIdentityRequest{}

func (ApphostRegisterIdentityRequest) ObjectType() string {
	return "mod.user.apphost_register_identity_request"
}

func (r ApphostRegisterIdentityRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *ApphostRegisterIdentityRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r ApphostRegisterIdentityRequest) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *ApphostRegisterIdentityRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *ApphostRegisterIdentityRequest) SignableHash() []byte { return signableHash(r) }

// SignableText: <filed by> asks to register an app until <timeout>
//
// Name and Origin stay out: each is up to 255 bytes of any text, and the text
// is ASCII within what a Coldcard signs. A text signature still covers them:
// mod/crypto prefixes the text with a commitment to SignableHash.
func (r *ApphostRegisterIdentityRequest) SignableText() string {
	return fmt.Sprintf("%s asks to register an app until %s",
		r.FiledBy.String(), signableTime(r.Timeout))
}

// Signer returns the identity whose signature the request carries: the host.
func (r *ApphostRegisterIdentityRequest) Signer() *astral.Identity { return r.FiledBy }

// ValidTimeout reports whether Timeout is within RequestTimeout of FiledAt.
func (r *ApphostRegisterIdentityRequest) ValidTimeout() bool {
	return ValidRequestTimeout(r.FiledAt, r.Timeout)
}

// Expired reports whether now is past Timeout.
func (r *ApphostRegisterIdentityRequest) Expired(now time.Time) bool {
	return now.After(r.Timeout.Time())
}

// SignedApphostRegisterIdentityRequest is the SwarmState form of an
// ApphostRegisterIdentityRequest.
type SignedApphostRegisterIdentityRequest struct {
	*ApphostRegisterIdentityRequest
	FiledBySig *crypto.Signature
}

func (SignedApphostRegisterIdentityRequest) ObjectType() string {
	return "mod.user.signed_apphost_register_identity_request"
}

func (r SignedApphostRegisterIdentityRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *SignedApphostRegisterIdentityRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r SignedApphostRegisterIdentityRequest) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *SignedApphostRegisterIdentityRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *SignedApphostRegisterIdentityRequest) Signature() *crypto.Signature { return r.FiledBySig }

// IsNil guards against both a nil receiver and an embedded nil body.
func (r *SignedApphostRegisterIdentityRequest) IsNil() bool {
	return r == nil || r.ApphostRegisterIdentityRequest == nil
}

func init() {
	astral.MustAdd(&ApphostRegisterIdentityRequest{}, &SignedApphostRegisterIdentityRequest{})
}
