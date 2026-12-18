package auth

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// Check declares no MarshalJSON or UnmarshalJSON: one would be promoted into every embedding action.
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

func NewCheck(actor *astral.Identity) Check {
	return Check{Nonce: astral.NewNonce(), ActorID: actor}
}

func (c Check) Id() astral.Nonce              { return c.Nonce }
func (c Check) Actor() *astral.Identity       { return c.ActorID }
func (c *Check) SetActor(id *astral.Identity) { c.ActorID = id }

type Authorizable interface {
	astral.Object
	Id() astral.Nonce
	Actor() *astral.Identity
	SetActor(*astral.Identity)
}

// Constrainable is implemented by actions that evaluate clause constraints; a clause with constraints never allows
// an action without it.
type Constrainable interface {
	ApplyConstraints(*astral.Bundle) bool
}

// ConstraintValidator is implemented by Constrainable actions that refuse a malformed constraints bundle before a
// clause carrying it is written.
type ConstraintValidator interface {
	ValidateConstraints(*astral.Bundle) error
}

func NoConstraints(cs *astral.Bundle) bool { return cs == nil || len(cs.Objects()) == 0 }

func init() { astral.MustAdd(&Check{}) }
