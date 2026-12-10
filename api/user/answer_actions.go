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
// that carry its permit. A Decline needs no action, since it grants nothing.
//
// Only the user adds and expels nodes (2026-12-01), so joins and expels are
// answers only the user may give; no tier is authorized for them.
//
// The actions evaluate no constraints, so a permit with constraints is refused
// (see SeeSwarmAction).
type (
	// ApproveAppRegistrationAction approves an app's registration, which the
	// app's host files.
	ApproveAppRegistrationAction struct {
		auth.Action
		RequestID *astral.ObjectID
	}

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

func (ApproveAppRegistrationAction) ObjectType() string {
	return "mod.user.approve_app_registration_action"
}
func (ApproveContractRequestAction) ObjectType() string {
	return "mod.user.approve_contract_request_action"
}
func (ApproveJoinAction) ObjectType() string  { return "mod.user.approve_join_action" }
func (ApproveExpelAction) ObjectType() string { return "mod.user.approve_expel_action" }

func (a ApproveAppRegistrationAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ApproveAppRegistrationAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ApproveAppRegistrationAction) ApplyConstraints(cs *astral.Bundle) bool {
	return noConstraints(cs)
}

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
		&ApproveAppRegistrationAction{}, &ApproveContractRequestAction{},
		&ApproveJoinAction{}, &ApproveExpelAction{},
	)
}
