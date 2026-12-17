package apphost

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// RegisterHandlerAction allows the identity to register a handler for queries addressed to itself.
type RegisterHandlerAction struct {
	auth.Check
}

func (RegisterHandlerAction) ObjectType() string { return "mod.apphost.register_handler_action" }

func (a RegisterHandlerAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *RegisterHandlerAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (RegisterHandlerAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManageHandlerAction allows the identity to bind a handler of another identity.
type ManageHandlerAction struct {
	auth.Check
}

func (ManageHandlerAction) ObjectType() string { return "mod.apphost.manage_handler_action" }

func (a ManageHandlerAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageHandlerAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageHandlerAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// CancelQueryAction allows the identity to cancel a query of another identity.
type CancelQueryAction struct {
	auth.Check
	QueryID astral.Nonce
}

func (CancelQueryAction) ObjectType() string { return "mod.apphost.cancel_query_action" }

func (a CancelQueryAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *CancelQueryAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (CancelQueryAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManageTokenAction allows the identity to create, list and delete access tokens of any identity.
type ManageTokenAction struct {
	auth.Check
	IdentityID *astral.Identity
}

func (ManageTokenAction) ObjectType() string { return "mod.apphost.manage_token_action" }

func (a ManageTokenAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageTokenAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageTokenAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// HoldObjectAction allows the identity to pin an object against removal.
type HoldObjectAction struct {
	auth.Check
	ObjectID *astral.ObjectID
}

func (HoldObjectAction) ObjectType() string { return "mod.apphost.hold_object_action" }

func (a HoldObjectAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *HoldObjectAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (HoldObjectAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&RegisterHandlerAction{})
	astral.MustAdd(&ManageHandlerAction{})
	astral.MustAdd(&CancelQueryAction{})
	astral.MustAdd(&ManageTokenAction{})
	astral.MustAdd(&HoldObjectAction{})
}
