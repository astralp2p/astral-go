package tcp

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ManageListenerAction allows the identity to open and close ephemeral TCP listeners.
type ManageListenerAction struct {
	auth.Check
}

func (ManageListenerAction) ObjectType() string { return "mod.tcp.manage_listener_action" }

func (a ManageListenerAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageListenerAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageListenerAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&ManageListenerAction{})
}
