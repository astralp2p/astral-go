package user

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// The answer actions request permission for Actor to approve the request
// RequestID, the entry ID of the stored signed request as in Approval. There
// is one action per request kind, so auth decides per kind who may approve, as
// for any action: through the handlers registered for it and the contracts
// that carry its permit. A Decline of these kinds needs no action, since it
// grants nothing. The actions of the app registration kind and the app request
// kind are in api/apphost; an app request's Decline counts only when its
// issuer is authorized for ApproveCustomRequestAction (see that type).
//
// Auth allows these actions to the user and to a ManageSwarmAction holder.
// Approving a join signs the Membership with the user key (see
// ApproveJoinAction); the appointed manager may ask its node for the user
// key's signature on a local query. A ManageSwarmAction holder also brings
// nodes in through user.adopt, issuing their Membership itself. The approve
// actions are not requestable.
//
// The actions evaluate no constraints, so a permit with constraints is refused
// (see SeeSwarmAction).
type (
	// ApproveContractRequestAction approves a ContractRequest.
	ApproveContractRequestAction struct {
		auth.Action
		RequestID *astral.ObjectID
	}

	// ApproveJoinAction approves a JoinRequest. Approving signs the membership
	// with the user key and writes no Approval (join decision 2a).
	ApproveJoinAction struct {
		auth.Action
		RequestID *astral.ObjectID
	}

	// ApproveExpelAction approves an ExpelRequest.
	ApproveExpelAction struct {
		auth.Action
		RequestID *astral.ObjectID
	}
)

func (ApproveContractRequestAction) ObjectType() string {
	return "mod.user.approve_contract_request_action"
}
func (ApproveJoinAction) ObjectType() string  { return "mod.user.approve_join_action" }
func (ApproveExpelAction) ObjectType() string { return "mod.user.approve_expel_action" }

func (a ApproveContractRequestAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ApproveContractRequestAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ApproveContractRequestAction) ApplyConstraints(cs *astral.Bundle) bool {
	return noConstraints(cs)
}

func (a ApproveJoinAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ApproveJoinAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ApproveJoinAction) ApplyConstraints(cs *astral.Bundle) bool { return noConstraints(cs) }

func (a ApproveExpelAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ApproveExpelAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ApproveExpelAction) ApplyConstraints(cs *astral.Bundle) bool { return noConstraints(cs) }

func init() {
	astral.MustAdd(
		&ApproveContractRequestAction{}, &ApproveJoinAction{}, &ApproveExpelAction{},
	)
}
