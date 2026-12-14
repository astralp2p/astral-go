package apphost

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ApproveCustomRequestAction requests permission for Actor to approve an app
// request. RequestID is the entry ID of the stored SignedCustomRequest, as in
// user.Approval. It is the answer action of the app request kind, and a
// Decline is checked the same way.
//
// Who may approve follows the request's Approver: the user alone for
// ApproverUser, answering with the user key; the user, or a node holding
// ManageSwarmAction with its node key, for ApproverManageSwarm. The action is
// not requestable, so an app cannot ask for the power to approve its own
// requests.
//
// The action evaluates no constraints, so a permit with constraints is
// refused.
type ApproveCustomRequestAction struct {
	auth.Action
	RequestID *astral.ObjectID
}

func (ApproveCustomRequestAction) ObjectType() string {
	return "mod.apphost.approve_custom_request_action"
}

func (a ApproveCustomRequestAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ApproveCustomRequestAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ApproveCustomRequestAction) ApplyConstraints(cs *astral.Bundle) bool {
	return noConstraints(cs)
}

func init() {
	astral.MustAdd(&ApproveCustomRequestAction{})
}
