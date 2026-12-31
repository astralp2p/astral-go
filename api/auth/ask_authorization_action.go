package auth

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// AskAuthorizationAction allows the identity to ask this node whether an identity may take an action.
type AskAuthorizationAction struct {
	Check
}

func (AskAuthorizationAction) ObjectType() string { return "mod.auth.ask_authorization_action" }

func (a AskAuthorizationAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *AskAuthorizationAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func init() { astral.MustAdd(&AskAuthorizationAction{}) }
