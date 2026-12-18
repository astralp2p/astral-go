package user

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// SeeSwarmAction allows the identity to read swarm state: the active contract's metadata, the sibling nodes and their
// link state, and the expulsions. EntryID narrows the read to one SwarmState entry; nil asks for the whole swarm.
type SeeSwarmAction struct {
	auth.Check
	EntryID *astral.ObjectID
}

func (SeeSwarmAction) ObjectType() string { return "mod.user.see_swarm_action" }

func (a SeeSwarmAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SeeSwarmAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SeeSwarmAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() { astral.MustAdd(&SeeSwarmAction{}) }
