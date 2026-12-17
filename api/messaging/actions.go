package messaging

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// SeeMailboxAction allows the identity to read the record of one mailbox.
type SeeMailboxAction struct {
	auth.Check
	MailboxID *astral.Identity
}

func (SeeMailboxAction) ObjectType() string { return "mod.messaging.see_mailbox_action" }

func (a SeeMailboxAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SeeMailboxAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SeeMailboxAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManageMailboxAction allows the identity to create and delete mailboxes.
type ManageMailboxAction struct {
	auth.Check
	MailboxID *astral.Identity
}

func (ManageMailboxAction) ObjectType() string { return "mod.messaging.manage_mailbox_action" }

func (a ManageMailboxAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageMailboxAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageMailboxAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// SendMessageAction allows the identity to send a message to another participant (asked of the sender).
type SendMessageAction struct {
	auth.Check
	ToID *astral.Identity
}

func (SendMessageAction) ObjectType() string { return "mod.messaging.send_message_action" }

func (a SendMessageAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SendMessageAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SendMessageAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ReceiveMessageAction allows the identity to take a message from another participant (asked of the recipient).
type ReceiveMessageAction struct {
	auth.Check
	FromID *astral.Identity
}

func (ReceiveMessageAction) ObjectType() string { return "mod.messaging.receive_message_action" }

func (a ReceiveMessageAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ReceiveMessageAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ReceiveMessageAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&SeeMailboxAction{})
	astral.MustAdd(&ManageMailboxAction{})
	astral.MustAdd(&SendMessageAction{})
	astral.MustAdd(&ReceiveMessageAction{})
}
