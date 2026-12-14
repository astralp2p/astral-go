package messaging

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// HostMailboxAction asks whether Host hosts the mailbox Actor: whether Host
// issued Actor an active contract with this permit. The actor is the identity
// the mailbox belongs to. Host is the hosting node. A node asks it, naming
// itself as Host, before it serves that mailbox.
//
// The node holds the mailbox under a contract it issues and both sign: Issuer
// the node, Subject the mailbox identity, and one permit for this action with
// Delegation 0 and no constraints. Auth resolves the request by starting at
// the mailbox, the contract's Subject, and re-entering as the issuer of each
// contract the mailbox is subject to. The root rule (astrald
// authmod.ChainIssuer) allows only when the walk reached an Issuer equal to
// Host, so a contract from another node does not authorize Host, and the
// contract never lets the mailbox act as the node. Delegation 0 keeps the
// mailbox from handing the hosting on.
//
// The action asks only whether the node may host the mailbox. It names no
// correspondent and no operation. Whom the owner writes to and takes mail from
// is SendAction and ReceiveAction; a grant of either is not a grant of this, and
// a grant of this is not a grant of either. The hosted_app permit
// (mod.apphost.hosted_app_action), by which the node relays for the identity,
// does not grant hosting, and a hosting permit does not grant relaying.
type HostMailboxAction struct {
	auth.Action                  // Actor: the mailbox identity
	Host        *astral.Identity // the hosting node, the contract's Issuer
}

func (HostMailboxAction) ObjectType() string { return "mod.messaging.host_mailbox_action" }

func (a HostMailboxAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *HostMailboxAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

// ApplyConstraints refuses a permit that carries any constraint, as SendAction
// does. The hosting permit carries none: the root rule binds Host to the
// contract's issuer, and the walk starts at the mailbox, so no constraint names
// either. Every constraint is therefore unknown to this action, and an unknown
// or malformed constraint is refused rather than ignored.
func (a HostMailboxAction) ApplyConstraints(cs *astral.Bundle) bool {
	return cs == nil || len(cs.Objects()) == 0
}

func init() { astral.MustAdd(&HostMailboxAction{}) }
