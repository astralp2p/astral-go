package messaging

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// HostMailboxAction is the permit of a mailbox hosting contract: Issuer the
// hosting node, Subject the mailbox identity, Delegation 0, no constraints,
// and no other permit. The mailbox's host is the contract's Issuer.
//
// No handler answers the action, so the walk of authority never allows it: a
// node reads the contract to find who hosts a mailbox. The contract grants no
// mail admission (SendAction, ReceiveAction) and no relaying.
type HostMailboxAction struct {
	auth.Action
}

func (HostMailboxAction) ObjectType() string { return "mod.messaging.host_mailbox_action" }

func (a HostMailboxAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *HostMailboxAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

// ApplyConstraints refuses a permit that carries any constraint.
func (a HostMailboxAction) ApplyConstraints(cs *astral.Bundle) bool {
	return cs == nil || len(cs.Objects()) == 0
}

func init() { astral.MustAdd(&HostMailboxAction{}) }
