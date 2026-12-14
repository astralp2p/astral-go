package user

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// AdoptNodeAction requests permission for Actor to bring Subject into the
// swarm with user.adopt. Auth allows it on a local query to the node itself,
// its appointed manager and the user. It is not requestable, so no stored
// permit can name it.
//
// On a node that holds ManageSwarmAction, a node or manager caller gets a
// Membership the node issues; the user caller always gets a Membership the
// user key issues.
//
// It evaluates no constraints, so a permit with constraints is refused (see
// SeeSwarmAction).
type AdoptNodeAction struct {
	auth.Action
	Subject *astral.Identity
}

func (AdoptNodeAction) ObjectType() string { return "mod.user.adopt_node_action" }

func (a AdoptNodeAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *AdoptNodeAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (a AdoptNodeAction) ApplyConstraints(cs *astral.Bundle) bool { return noConstraints(cs) }

func init() { astral.MustAdd(&AdoptNodeAction{}) }
