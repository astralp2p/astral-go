package user

import (
	"fmt"
	"io"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// Expulsion is the unsigned body of a swarm ban: Issuer permanently bans Subject
// from the swarm. Wrap it in SignedExpulsion before storing, propagating, or
// verifying. A ban is identity-level and irreversible.
type Expulsion struct {
	Issuer     *astral.Identity
	Subject    *astral.Identity
	ExpelledAt astral.Time

	// RequestID names the expel request this expulsion answers: the entry ID
	// (astral.ResolveObjectID) of the stored signed request. Nil when the user
	// expels with no request.
	//
	// SignableText leaves it out, so the text a Coldcard user reads does not
	// change. A text signature still covers it: mod/crypto prefixes the text
	// with a commitment, the first 15 bytes of SignableHash, which RequestID
	// changes.
	//
	// why: fields encode in order with no tags, so appending keeps the earlier
	// fields at their offsets. New swarms only: an expulsion encoded without
	// this field does not decode.
	RequestID *astral.ObjectID
}

var _ crypto.SignableTextObject = &Expulsion{}

func (Expulsion) ObjectType() string { return "mod.user.expulsion" }

func (e Expulsion) WriteTo(w io.Writer) (int64, error)     { return astral.Objectify(&e).WriteTo(w) }
func (e *Expulsion) ReadFrom(src io.Reader) (int64, error) { return astral.Objectify(e).ReadFrom(src) }

func (e Expulsion) MarshalJSON() ([]byte, error)  { return astral.Objectify(&e).MarshalJSON() }
func (e *Expulsion) UnmarshalJSON(b []byte) error { return astral.Objectify(e).UnmarshalJSON(b) }

func (e *Expulsion) SignableHash() []byte { return signableHash(e) }

func (e *Expulsion) SignableText() string {
	return fmt.Sprintf("%s expels %s from the swarm", e.Issuer.String(), e.Subject.String())
}

// Signer returns the identity whose signature the expulsion carries: the
// user key, in a SwarmState expel (a ManageSwarm holder's expel: pending
// operator decision).
func (e *Expulsion) Signer() *astral.Identity { return e.Issuer }

// SignedExpulsion pairs an Expulsion body with the issuer's signature. It is the
// wire, stored, and propagated form of a ban.
type SignedExpulsion struct {
	*Expulsion
	IssuerSig *crypto.Signature
}

var _ astral.Object = &SignedExpulsion{}

func (SignedExpulsion) ObjectType() string { return "mod.user.signed_expulsion" }

func (e SignedExpulsion) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&e).WriteTo(w)
}
func (e *SignedExpulsion) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(e).ReadFrom(src)
}

func (e SignedExpulsion) MarshalJSON() ([]byte, error)  { return astral.Objectify(&e).MarshalJSON() }
func (e *SignedExpulsion) UnmarshalJSON(b []byte) error { return astral.Objectify(e).UnmarshalJSON(b) }

func (e *SignedExpulsion) Signature() *crypto.Signature { return e.IssuerSig }

// IsNil guards against both a nil receiver and an embedded nil *Expulsion.
func (e *SignedExpulsion) IsNil() bool { return e == nil || e.Expulsion == nil }

func init() {
	astral.MustAdd(&Expulsion{})
	astral.MustAdd(&SignedExpulsion{})
}
