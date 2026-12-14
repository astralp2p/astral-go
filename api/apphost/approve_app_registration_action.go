package apphost

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ApproveAppRegistrationAction requests permission for Actor to approve an
// app's registration, which the app's host files. RequestID is the entry ID
// of the stored SignedRegisterIdentityRequest, as in user.Approval. It is the
// answer action of the registration kind, as the actions of api/user are of
// theirs.
//
// The action evaluates no constraints, so a permit with constraints is
// refused.
type ApproveAppRegistrationAction struct {
	auth.Action
	RequestID *astral.ObjectID
}

func (ApproveAppRegistrationAction) ObjectType() string {
	return "mod.apphost.approve_app_registration_action"
}

func (a ApproveAppRegistrationAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ApproveAppRegistrationAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ApproveAppRegistrationAction) ApplyConstraints(cs *astral.Bundle) bool {
	return noConstraints(cs)
}

func noConstraints(cs *astral.Bundle) bool { return cs == nil || len(cs.Objects()) == 0 }

func init() {
	astral.MustAdd(&ApproveAppRegistrationAction{})
}
