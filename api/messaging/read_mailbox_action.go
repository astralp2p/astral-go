package messaging

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ReadMailboxAction allows the identity to list and read the mailbox of MailboxID. It grants no stamp, send, archive
// or wait. No contract carries it: a node signs with the key of every identity it minted, so no contract proves consent.
type ReadMailboxAction struct {
	auth.Check
	MailboxID *astral.Identity
}

func (ReadMailboxAction) ObjectType() string { return "mod.messaging.read_mailbox_action" }

func (a ReadMailboxAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ReadMailboxAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func init() { astral.MustAdd(&ReadMailboxAction{}) }
