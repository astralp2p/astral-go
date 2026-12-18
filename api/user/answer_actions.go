package user

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ApproveContractRequestAction allows the identity to approve the contract request RequestID, the entry ID of the
// stored signed request.
type ApproveContractRequestAction struct {
	auth.Check
	RequestID *astral.ObjectID
}

// AnswerRequestAction allows the identity to answer the pending swarm request RequestID on this node.
type AnswerRequestAction struct {
	auth.Check
	RequestID *astral.ObjectID
}

func (ApproveContractRequestAction) ObjectType() string {
	return "mod.user.approve_contract_request_action"
}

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

func (a AnswerRequestAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *AnswerRequestAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a AnswerRequestAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&ApproveContractRequestAction{}, &AnswerRequestAction{})
}
