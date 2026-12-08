package nodes

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ConnectAction requests permission for Actor, the caller, to keep
// connectivity with this node. The node being called checks it, in the ops a
// sibling calls as itself to link to it or keep a link with it:
// nodes.resolve_endpoints, nodes.migrate_session, nat.node_punch,
// nat.node_consume_hole, nat.reflect_udp, kcp.new_ephemeral_listener,
// kcp.close_ephemeral_listener, kcp.set_endpoint_local_port and
// kcp.remove_endpoint_local_port.
//
// It carries no nouns. It covers no network administration, which stays
// auth.AdminNetworkAction.
//
// why a permit of one does not allow the other: a permit matches by action
// type alone, and the split lets a sibling link without administering the
// network. The called node may still admit an AdminNetworkAction holder to
// ConnectAction through its own handler, for the caller only.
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
