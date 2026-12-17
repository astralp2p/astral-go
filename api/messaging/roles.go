package messaging

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// HostedMailboxRole is held by an identity whose mailbox this node hosts.
type HostedMailboxRole struct {
	auth.RoleCheck
}

func (HostedMailboxRole) ObjectType() string { return "mod.messaging.hosted_mailbox_role" }

func (r HostedMailboxRole) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *HostedMailboxRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r HostedMailboxRole) MarshalJSON() ([]byte, error) { return astral.Objectify(&r).MarshalJSON() }
func (r *HostedMailboxRole) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (HostedMailboxRole) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&HostedMailboxRole{})
}
