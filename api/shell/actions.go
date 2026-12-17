package shell

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// OpenShellAction allows the identity to open a shell session that reaches every op.
type OpenShellAction struct {
	auth.Check
}

func (OpenShellAction) ObjectType() string { return "mod.shell.open_shell_action" }

func (a OpenShellAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *OpenShellAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (OpenShellAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// SudoAction allows the identity to act as AsID: shell with As, sign with its key, sign a contract as issuer or subject.
type SudoAction struct {
	auth.Check
	AsID *astral.Identity
}

func (SudoAction) ObjectType() string { return "mod.shell.sudo_action" }

func (a SudoAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SudoAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SudoAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&OpenShellAction{})
	astral.MustAdd(&SudoAction{})
}
