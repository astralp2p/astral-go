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
// The action of the app registration kind is in api/apphost.
//
// Only the user adds and expels nodes (2026-12-01), so joins and expels are
// answers only the user may give; no power permit covers them.
//
// The actions evaluate no constraints, so a permit with constraints is refused
// (see SeeSwarmAction).
type (
	// ApproveContractRequestAction approves a ContractRequest.
	ApproveContractRequestAction struct {
		auth.Check
		RequestID *astral.ObjectID
	}

	// ApproveJoinAction approves a JoinRequest. Approving signs the membership
	// with the user key and writes no Approval (join decision 2a).
	ApproveJoinAction struct {
		auth.Check
		RequestID *astral.ObjectID
	}

	// ApproveExpelAction approves an ExpelRequest.
	ApproveExpelAction struct {
		auth.Check
		RequestID *astral.ObjectID
	}
)

// AnswerRequestAction is the right to call user.answer_request on a node. Actor
// is the caller. The node decides who holds it: the node, the swarm user, the
// appointed manager, and only for local queries. RequestID names the request
// the call answers.
type AnswerRequestAction struct {
	auth.Check
	RequestID *astral.ObjectID
}

func (ApproveContractRequestAction) ObjectType() string {
	return "mod.user.approve_contract_request_action"
}
func (ApproveJoinAction) ObjectType() string  { return "mod.user.approve_join_action" }
func (ApproveExpelAction) ObjectType() string { return "mod.user.approve_expel_action" }

func (AnswerRequestAction) ObjectType() string { return "mod.user.answer_request_action" }

func (a ApproveContractRequestAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ApproveContractRequestAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ApproveContractRequestAction) ApplyConstraints(cs *astral.Bundle) bool {
	return auth.NoConstraints(cs)
}

func (a ApproveJoinAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ApproveJoinAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ApproveJoinAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func (a ApproveExpelAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ApproveExpelAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ApproveExpelAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func (a AnswerRequestAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *AnswerRequestAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a AnswerRequestAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(
		&ApproveContractRequestAction{}, &ApproveJoinAction{}, &ApproveExpelAction{},
		&AnswerRequestAction{},
	)
}
