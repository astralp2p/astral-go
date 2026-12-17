package auth

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// Check is the base struct embedded by every role and action: mod.auth.check.
// It holds one authorization check: its nonce and the actor it is about.
//
// why: an embedded field is a Blueprint field, and a Blueprint field names a registered
// type. As a plain struct, Check leaves every embedding role and action undescribable.
// Registered, it encodes to the same bytes it did inline.
//
// Check declares no MarshalJSON or UnmarshalJSON. Most embedding actions declare neither,
// so a JSON method here would be promoted into them and encode the embedded fields alone.
type Check struct {
	Nonce   astral.Nonce
	ActorID *astral.Identity
}

func (Check) ObjectType() string { return "mod.auth.check" }

func (c Check) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&c).WriteTo(w)
}

func (c *Check) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(c).ReadFrom(r)
}

// NewCheck returns a Check with a fresh nonce and the given actor.
func NewCheck(actor *astral.Identity) Check {
	return Check{Nonce: astral.NewNonce(), ActorID: actor}
}

func (c Check) Id() astral.Nonce              { return c.Nonce }
func (c Check) Actor() *astral.Identity       { return c.ActorID }
func (c *Check) SetActor(id *astral.Identity) { c.ActorID = id }

// Authorizable is satisfied by every role and action: it can be passed to Authorize.
type Authorizable interface {
	astral.Object
	Id() astral.Nonce
	Actor() *astral.Identity
	SetActor(*astral.Identity)
}

// Constrainable is implemented by roles and actions that evaluate clause constraints.
// A type that does NOT implement this interface is permitted regardless of constraints.
type Constrainable interface {
	ApplyConstraints(*astral.Bundle) bool
}

// ConstraintValidator is implemented by Constrainable types that can refuse a
// malformed constraints bundle before a clause carrying it is written.
type ConstraintValidator interface {
	ValidateConstraints(*astral.Bundle) error
}

// NoConstraints reports whether cs holds no constraint. A role or action that
// evaluates no constraints uses it, so a clause carrying any is refused.
func NoConstraints(cs *astral.Bundle) bool { return cs == nil || len(cs.Objects()) == 0 }

func init() { astral.MustAdd(&Check{}) }
