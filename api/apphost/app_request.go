package apphost

import (
	"fmt"
	"io"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
)

// MaxAppIntent is the longest Intent, in printable ASCII bytes.
const MaxAppIntent = 64

// AppRequest asks the swarm for a yes or no about Intent, for Subject. A
// hosted app raises it through its host, which files it as FiledBy, the app,
// and signs it with the app's key. The user, or a ManageSwarmAction holder,
// answers it with a user.SignedApproval or user.SignedDecline.
//
// Intent is the app's own claim, which no one verifies. Every member keeps it
// for good.
type AppRequest struct {
	FiledBy *astral.Identity // the app that raises it; signer
	FiledAt astral.Time
	Timeout astral.Time      // at most FiledAt + user.RequestTimeout
	Subject *astral.Identity // any identity the request concerns
	Intent  astral.String8   // app-defined, at most MaxAppIntent printable ASCII bytes
}

var _ crypto.SignableTextObject = &AppRequest{}

// NewAppRequest returns a request filed now, with the default Timeout. It
// checks nothing: ValidBody does.
func NewAppRequest(app, subject *astral.Identity, intent string) *AppRequest {
	now := astral.Now()
	return &AppRequest{
		FiledBy: app,
		FiledAt: now,
		Timeout: user.RequestDeadline(now),
		Subject: subject,
		Intent:  astral.String8(intent),
	}
}

func (AppRequest) ObjectType() string { return "mod.apphost.app_request" }

func (r AppRequest) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&r).WriteTo(w) }
func (r *AppRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r AppRequest) MarshalJSON() ([]byte, error)  { return astral.Objectify(&r).MarshalJSON() }
func (r *AppRequest) UnmarshalJSON(b []byte) error { return astral.Objectify(r).UnmarshalJSON(b) }

func (r *AppRequest) SignableHash() []byte { return signableHash(r) }

// SignableText: <filed by> asks for <intent> for <subject>
//
// An Intent that ValidBody refuses shows as "invalid", so the line stays
// printable ASCII of at most 212 bytes.
func (r *AppRequest) SignableText() string {
	intent := "invalid"
	if r.validIntent() {
		intent = string(r.Intent)
	}
	return fmt.Sprintf("%s asks for %s for %s", r.FiledBy.String(), intent, r.Subject.String())
}

// Signer returns the identity whose signature the request carries: the app.
func (r *AppRequest) Signer() *astral.Identity { return r.FiledBy }

// ValidBody reports whether the request's own fields are well formed: a
// nonzero FiledBy and Subject, a valid Intent and a valid Timeout. It checks
// no signature and no contract.
func (r *AppRequest) ValidBody() bool {
	return !r.FiledBy.IsZero() && !r.Subject.IsZero() && r.validIntent() &&
		user.ValidRequestTimeout(r.FiledAt, r.Timeout)
}

// validIntent reports whether Intent is 1 to MaxAppIntent bytes of printable
// ASCII, 0x20 to 0x7e.
func (r *AppRequest) validIntent() bool {
	if len(r.Intent) == 0 || len(r.Intent) > MaxAppIntent {
		return false
	}
	for i := 0; i < len(r.Intent); i++ {
		if r.Intent[i] < 0x20 || r.Intent[i] > 0x7e {
			return false
		}
	}
	return true
}

// SignedAppRequest is the SwarmState form of an AppRequest.
type SignedAppRequest struct {
	*AppRequest
	FiledBySig *crypto.Signature
}

func (SignedAppRequest) ObjectType() string { return "mod.apphost.signed_app_request" }

func (r SignedAppRequest) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&r).WriteTo(w) }
func (r *SignedAppRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r SignedAppRequest) MarshalJSON() ([]byte, error)  { return astral.Objectify(&r).MarshalJSON() }
func (r *SignedAppRequest) UnmarshalJSON(b []byte) error { return astral.Objectify(r).UnmarshalJSON(b) }

func (r *SignedAppRequest) Signature() *crypto.Signature { return r.FiledBySig }

// IsNil guards against both a nil receiver and an embedded nil body.
func (r *SignedAppRequest) IsNil() bool { return r == nil || r.AppRequest == nil }

func init() { astral.MustAdd(&AppRequest{}, &SignedAppRequest{}) }
