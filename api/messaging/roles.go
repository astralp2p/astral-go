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

func init() {
	astral.MustAdd(&HostedMailboxRole{})
}
