package nodes

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ConnectAction requests permission for Actor to keep connectivity with this
// node: the action a sibling checks before it links to, or keeps a link with,
// another node of its swarm.
//
// It carries no nouns. It covers no network administration, which stays
// auth.AdminNetworkAction.
type ConnectAction struct {
	auth.Action
}

func (ConnectAction) ObjectType() string { return "mod.nodes.connect_action" }

func (a ConnectAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ConnectAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

// ApplyConstraints refuses a permit that carries any constraint. This action
// does not evaluate constraints, and an action that does not evaluate them is
// permitted regardless of them — so a permit narrowed by its issuer would be
// honoured in full. Refusing is the bar that keeps the deferral safe until
// constraints are implemented.
func (a ConnectAction) ApplyConstraints(cs *astral.Bundle) bool {
	return cs == nil || len(cs.Objects()) == 0
}

func init() { astral.MustAdd(&ConnectAction{}) }
