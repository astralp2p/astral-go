package auth

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// ManageAuthorizerAction allows the identity to set, list and remove external authorizers.
// TargetID is the actor an authorizer answers for; nil is an authorizer for every actor.
type ManageAuthorizerAction struct {
	Check
	Action   astral.String8
	TargetID *astral.Identity
}

func (ManageAuthorizerAction) ObjectType() string { return "mod.auth.manage_authorizer_action" }

func (a ManageAuthorizerAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageAuthorizerAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageAuthorizerAction) ApplyConstraints(cs *astral.Bundle) bool { return NoConstraints(cs) }

func init() {
	astral.MustAdd(&ManageAuthorizerAction{})
}
