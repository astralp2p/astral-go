package apphost

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ApproveAppRegistrationAction allows the identity to approve an app registration request. RequestID is the entry ID
// of the stored SignedRegisterIdentityRequest.
type ApproveAppRegistrationAction struct {
	auth.Check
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
	return auth.NoConstraints(cs)
}

func init() {
	astral.MustAdd(&ApproveAppRegistrationAction{})
}
