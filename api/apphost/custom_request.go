package apphost

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
)

// The bounds of a CustomRequest's app-supplied fields.
const (
	MaxCustomDisplayText = 120  // printable ASCII bytes
	MaxCustomPayload     = 1024 // bytes
)

// ApproverLevel is who may answer a CustomRequest. The app chooses it for each
// request; the host signs it into the request, so no one lowers it after.
type ApproverLevel astral.String8

const (
	// ApproverUser: the user alone answers, with the user key.
	ApproverUser ApproverLevel = "user"
	// ApproverManageSwarm: the user, or a node holding ManageSwarmAction with
	// its node key.
	ApproverManageSwarm ApproverLevel = "manage_swarm"
)

// IsValid reports whether l is one of the declared levels.
func (l ApproverLevel) IsValid() bool { return l == ApproverUser || l == ApproverManageSwarm }

func (l ApproverLevel) String() string { return string(l) }

// --- codec: the enum encodes as its string8 word, as user.RequestStatus ---

func (*ApproverLevel) ObjectType() string                  { return "mod.apphost.approver_level" }
func (*ApproverLevel) UnderlyingPrimitive() string         { return "string8" }
func (l ApproverLevel) WriteTo(w io.Writer) (int64, error) { return astral.String8(l).WriteTo(w) }
func (l *ApproverLevel) ReadFrom(r io.Reader) (int64, error) {
	return (*astral.String8)(l).ReadFrom(r)
}
func (l ApproverLevel) MarshalJSON() ([]byte, error)  { return json.Marshal(string(l)) }
func (l *ApproverLevel) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, (*string)(l)) }

// CustomRequest is a request an app raises through its host: a yes or no from
// the approvers Approver names, about Payload, which only the app reads. The
// app is no swarm member and cannot sign an entry, so FiledBy, its host,
// files the request and signs it. The answers are the user.SignedApproval and
// user.SignedDecline of every request kind, and ApproveCustomRequestAction
// says who may approve. The host closes the request with a
// SignedCustomRequestResult and delivers the outcome to the app.
//
// DisplayText is the only content an approver reads. It is the app's own
// claim, which no one verifies; without it the approver sees only App and the
// payload's size and hash. Every member keeps the request for good.
type CustomRequest struct {
	FiledBy     *astral.Identity // the host node: signer, a swarm member
	App         *astral.Identity // the hosted app, as the host claims
	Approver    ApproverLevel
	DisplayText astral.String8 // optional, at most MaxCustomDisplayText printable ASCII bytes; unverified
	Payload     astral.Bytes16 // opaque, at most MaxCustomPayload bytes
	FiledAt     astral.Time
	Timeout     astral.Time // answerable until then, at most user.RequestTimeout after FiledAt
}

var _ crypto.SignableTextObject = &CustomRequest{}

// NewCustomRequest returns a request filed now, answerable for timeout; a zero
// timeout is user.RequestTimeout. It copies payload and checks nothing:
// ValidBody does.
func NewCustomRequest(filedBy, app *astral.Identity, approver ApproverLevel, displayText string, payload []byte, timeout time.Duration) *CustomRequest {
	if timeout == 0 {
		timeout = user.RequestTimeout
	}
	now := astral.Now()
	return &CustomRequest{
		FiledBy:     filedBy,
		App:         app,
		Approver:    approver,
		DisplayText: astral.String8(displayText),
		Payload:     append(astral.Bytes16(nil), payload...),
		FiledAt:     now,
		Timeout:     astral.Time(now.Time().Add(timeout)),
	}
}

func (CustomRequest) ObjectType() string { return "mod.apphost.custom_request" }

func (r CustomRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *CustomRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r CustomRequest) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *CustomRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *CustomRequest) SignableHash() []byte { return signableHash(r) }

// SignableText: App request needs <level> from app <app> body <16 hex>
//
// <16 hex> is the first 8 bytes of the SHA-256 of Payload. A level other than
// the declared two shows as "invalid". The line is at most 128 bytes.
// DisplayText stays out: it is unverified text of the app's. A text signature
// still covers it and the payload: mod/crypto prefixes the text with a
// commitment to SignableHash.
func (r *CustomRequest) SignableText() string {
	level := "invalid"
	if r.Approver.IsValid() {
		level = r.Approver.String()
	}
	body := sha256.Sum256(r.Payload)
	return fmt.Sprintf("App request needs %s from app %s body %s",
		level, r.App.String(), hex.EncodeToString(body[:8]))
}

// Signer returns the identity whose signature the request carries: the host.
func (r *CustomRequest) Signer() *astral.Identity { return r.FiledBy }

// ValidTimeout reports whether Timeout is within user.RequestTimeout of
// FiledAt.
func (r *CustomRequest) ValidTimeout() bool {
	return user.ValidRequestTimeout(r.FiledAt, r.Timeout)
}

// Expired reports whether now is past Timeout.
func (r *CustomRequest) Expired(now time.Time) bool {
	return now.After(r.Timeout.Time())
}

// ValidBody reports whether the request's own fields are well formed: a
// nonzero FiledBy and App, a declared Approver, DisplayText of at most
// MaxCustomDisplayText printable ASCII bytes, a Payload of at most
// MaxCustomPayload bytes, and a valid Timeout. SwarmState admits no request
// without it. It checks no signature and no membership.
func (r *CustomRequest) ValidBody() bool {
	return !r.FiledBy.IsZero() && !r.App.IsZero() &&
		r.Approver.IsValid() &&
		len(r.DisplayText) <= MaxCustomDisplayText && printableASCII(string(r.DisplayText)) &&
		len(r.Payload) <= MaxCustomPayload &&
		r.ValidTimeout()
}

// printableASCII reports whether s holds only bytes 0x20 to 0x7e.
func printableASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

// SignedCustomRequest is the SwarmState form of a CustomRequest.
type SignedCustomRequest struct {
	*CustomRequest
	FiledBySig *crypto.Signature
}

func (SignedCustomRequest) ObjectType() string { return "mod.apphost.signed_custom_request" }

func (r SignedCustomRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *SignedCustomRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r SignedCustomRequest) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *SignedCustomRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *SignedCustomRequest) Signature() *crypto.Signature { return r.FiledBySig }

// IsNil guards against both a nil receiver and an embedded nil body.
func (r *SignedCustomRequest) IsNil() bool { return r == nil || r.CustomRequest == nil }

func init() {
	var level ApproverLevel
	astral.MustAdd(&level, &CustomRequest{}, &SignedCustomRequest{})
}
