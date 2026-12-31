package auth

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// ConstrainedAction is the question a node puts to an external authority about an action of a type registered at
// runtime when contracts on the way to the actor constrain it. The node does not judge those constraints.
//
// Constraints holds the constraints of one contract clause per bundle, the clause nearest the caller first. The
// authority allows the action only when it accepts every bundle.
type ConstrainedAction struct {
	Action      astral.Object
	Constraints []*astral.Bundle
}

func (ConstrainedAction) ObjectType() string { return "mod.auth.constrained_action" }

func (a ConstrainedAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ConstrainedAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (a ConstrainedAction) MarshalJSON() ([]byte, error) { return astral.Objectify(&a).MarshalJSON() }
func (a *ConstrainedAction) UnmarshalJSON(b []byte) error {
	return astral.Objectify(a).UnmarshalJSON(b)
}

func init() { astral.MustAdd(&ConstrainedAction{}) }
