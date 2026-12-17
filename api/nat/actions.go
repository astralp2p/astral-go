package nat

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// TraverseAction allows the identity to take part in NAT traversal with this node: punch, reflect UDP, consume a hole as responder.
type TraverseAction struct {
	auth.Check
}

func (TraverseAction) ObjectType() string { return "mod.nat.traverse_action" }

func (a TraverseAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *TraverseAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (TraverseAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// PunchAction allows the identity to make this node punch a hole to a peer and consume it as initiator.
type PunchAction struct {
	auth.Check
}

func (PunchAction) ObjectType() string { return "mod.nat.punch_action" }

func (a PunchAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *PunchAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (PunchAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// SeeHolesAction allows the identity to list holes.
type SeeHolesAction struct {
	auth.Check
}

func (SeeHolesAction) ObjectType() string { return "mod.nat.see_holes_action" }

func (a SeeHolesAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SeeHolesAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SeeHolesAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ConfigureNatAction allows the identity to enable and disable NAT traversal.
type ConfigureNatAction struct {
	auth.Check
}

func (ConfigureNatAction) ObjectType() string { return "mod.nat.configure_nat_action" }

func (a ConfigureNatAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ConfigureNatAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ConfigureNatAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&TraverseAction{})
	astral.MustAdd(&PunchAction{})
	astral.MustAdd(&SeeHolesAction{})
	astral.MustAdd(&ConfigureNatAction{})
}
