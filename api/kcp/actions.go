package kcp

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ManageEndpointPortAction allows the identity to open and close ephemeral KCP listeners and map endpoint ports during traversal.
type ManageEndpointPortAction struct {
	auth.Check
}

func (ManageEndpointPortAction) ObjectType() string { return "mod.kcp.manage_endpoint_port_action" }

func (a ManageEndpointPortAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageEndpointPortAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageEndpointPortAction) ApplyConstraints(cs *astral.Bundle) bool {
	return auth.NoConstraints(cs)
}

// SeeEndpointPortsAction allows the identity to list endpoint port mappings.
type SeeEndpointPortsAction struct {
	auth.Check
}

func (SeeEndpointPortsAction) ObjectType() string { return "mod.kcp.see_endpoint_ports_action" }

func (a SeeEndpointPortsAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SeeEndpointPortsAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SeeEndpointPortsAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&ManageEndpointPortAction{})
	astral.MustAdd(&SeeEndpointPortsAction{})
}
