package apphost

import (
	"fmt"
	"io"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
)

// RegisterIdentityRequest asks for a new app identity on the node FiledBy.
// apphost.register files it for the app that calls, and FiledBy signs it,
// because the app has no identity yet. A swarm manager or the host
// approves it, as auth allows. The host then mints the app's identity, and its
// hosting contract to the app names the entry ID of the
// SignedRegisterIdentityRequest as RequestID.
//
// Name and Origin are display fields for the approver. The host copies them
// from the call and verifies neither: Name is the app's own claim, and Origin
// is the caller's web origin, empty for local IPC.
//
// note: the fields are proposed defaults; the design names the request, not
// its fields.
type RegisterIdentityRequest struct {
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
	// RegisterRequest, with its defaults resolved by its RequestsVFS and
	// RequestsEvaluator methods.
	RequestsVFS       astral.Bool
	RequestsEvaluator astral.Bool

	// Attachments is the ID of the object that holds the Attachments bytes of
	// the call's RegisterRequest, and nil when it sent none. FiledBy stores the
	// object. The bytes are the app's own claim, as Name is.
	Attachments *astral.ObjectID

	FiledAt astral.Time
	Timeout astral.Time // answerable until then, at most an hour after FiledAt
}

var _ crypto.SignableTextObject = &RegisterIdentityRequest{}

func (RegisterIdentityRequest) ObjectType() string {
	return "mod.apphost.register_identity_request"
}

func (r RegisterIdentityRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *RegisterIdentityRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r RegisterIdentityRequest) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *RegisterIdentityRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *RegisterIdentityRequest) SignableHash() []byte { return signableHash(r) }

// SignableText: <filed by> asks to register an app until <timeout>
//
// Name and Origin stay out: each is up to 255 bytes of any text, and the text
// is ASCII within what a Coldcard signs. A text signature still covers them:
// mod/crypto prefixes the text with a commitment to SignableHash.
func (r *RegisterIdentityRequest) SignableText() string {
	return fmt.Sprintf("%s asks to register an app until %s",
		r.FiledBy.String(), signableTime(r.Timeout))
}

// Signer returns the identity whose signature the request carries: the host.
func (r *RegisterIdentityRequest) Signer() *astral.Identity { return r.FiledBy }

// ValidTimeout reports whether Timeout is within user.RequestTimeout of
// FiledAt.
func (r *RegisterIdentityRequest) ValidTimeout() bool {
	return user.ValidRequestTimeout(r.FiledAt, r.Timeout)
}

// Expired reports whether now is past Timeout.
func (r *RegisterIdentityRequest) Expired(now time.Time) bool {
	return now.After(r.Timeout.Time())
}

// SignedRegisterIdentityRequest is the SwarmState form of a
// RegisterIdentityRequest.
type SignedRegisterIdentityRequest struct {
	*RegisterIdentityRequest
	FiledBySig *crypto.Signature
}

func (SignedRegisterIdentityRequest) ObjectType() string {
	return "mod.apphost.signed_register_identity_request"
}

func (r SignedRegisterIdentityRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *SignedRegisterIdentityRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r SignedRegisterIdentityRequest) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *SignedRegisterIdentityRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *SignedRegisterIdentityRequest) Signature() *crypto.Signature { return r.FiledBySig }

// IsNil guards against both a nil receiver and an embedded nil body.
func (r *SignedRegisterIdentityRequest) IsNil() bool {
	return r == nil || r.RegisterIdentityRequest == nil
}

// signableHash is the hash a signer signs: the hash of obj's object ID, as
// for the requests of api/user.
func signableHash(obj astral.Object) []byte {
	id, err := astral.ResolveObjectID(obj)
	if err != nil {
		return nil
	}
	return id.Hash[:]
}

// signableTime is the fixed 19-byte time every signable line ends with, as
// in api/user.
func signableTime(t astral.Time) string { return t.Time().Format("2006-01-02 15:04:05") }

func init() {
	astral.MustAdd(&RegisterIdentityRequest{}, &SignedRegisterIdentityRequest{})
}
