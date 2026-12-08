package auth

import (
	"fmt"
	"io"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// Contract is the unsigned body of an authorization grant from Issuer to Subject.
// Wrap it in SignedContract before indexing or verifying.
type Contract struct {
	Issuer  *astral.Identity
	Subject *astral.Identity
	Permits []*Permit

	ExpiresAt astral.Time

	// RequestID names the request this contract answers: the entry ID
	// (astral.ResolveObjectID) of the stored signed request, not the ID of the
	// request body. An offer (a contract only its issuer has signed) and the
	// contract its subject completes from it carry the same RequestID. Nil when
	// the contract answers no stored request.
	//
	// The link never adds or redirects authority: a contract has authority only
	// when both its issuer and its subject signed it.
	//
	// why a request, not its answer: an offer is itself the answer, and an
	// entry cannot name an entry that contains it.
	// why last: fields encode in order with no tags; appending keeps the
	// earlier fields at their offsets, and the layout is astral-go main's.
	// New swarms only (D11): a contract encoded with another field layout does
	// not decode.
	RequestID *astral.ObjectID
}

type Permit struct {
	Action      astral.String8 // object type of an action
	Constraints *astral.Bundle // list of constraints
	Delegation  astral.Uint8   // hops allowed below a link carrying this permit; 0 = non-delegable
}

var _ astral.Object = &Permit{}
var _ crypto.SignableTextObject = &Contract{}

func (Permit) ObjectType() string { return "mod.auth.permit" }

func (p Permit) WriteTo(w io.Writer) (int64, error)   { return astral.Objectify(&p).WriteTo(w) }
func (p *Permit) ReadFrom(r io.Reader) (int64, error) { return astral.Objectify(p).ReadFrom(r) }

func (p Permit) MarshalJSON() ([]byte, error)  { return astral.Objectify(&p).MarshalJSON() }
func (p *Permit) UnmarshalJSON(b []byte) error { return astral.Objectify(p).UnmarshalJSON(b) }

// Allows reports whether p permits the action: the action type must match and,
// for Constrainable actions, the permit's constraints must pass.
func (p *Permit) Allows(action ActionObject) bool {
	if string(p.Action) != action.ObjectType() {
		return false
	}
	if ca, ok := action.(Constrainable); ok {
		return ca.ApplyConstraints(p.Constraints)
	}
	return true
}

// HasPermit returns all permits in this contract that match the given action type.
// Empty result means the contract grants no such permission.
func (c *Contract) HasPermit(action string) []*Permit {
	if c.Permits == nil {
		return nil
	}
	var result []*Permit
	for _, p := range c.Permits {
		if string(p.Action) == action {
			result = append(result, p)
		}
	}
	return result
}

func (Contract) ObjectType() string { return "mod.auth.contract" }

func (c Contract) WriteTo(w io.Writer) (int64, error)   { return astral.Objectify(&c).WriteTo(w) }
func (c *Contract) ReadFrom(r io.Reader) (int64, error) { return astral.Objectify(c).ReadFrom(r) }

func (c Contract) MarshalJSON() ([]byte, error)  { return astral.Objectify(&c).MarshalJSON() }
func (c *Contract) UnmarshalJSON(b []byte) error { return astral.Objectify(c).UnmarshalJSON(b) }

func (c *Contract) SignableHash() []byte {
	id, err := astral.ResolveObjectID(c)
	if err != nil {
		return nil
	}
	return id.Hash[:]
}

func (c *Contract) SignableText() string {
	return fmt.Sprintf(
		"%s grants %s permits (%d) until %s",
		c.Issuer.String(),
		c.Subject.String(),
		len(c.Permits),
		c.ExpiresAt.Time().Format("2006-01-02 15:04:05"),
	)
}

func init() {
	astral.MustAdd(&Contract{})
	astral.MustAdd(&Permit{})
}
