package services

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

type DiscoverServiceAction struct {
	auth.Check
	Service astral.String8
	NodeID  *astral.Identity
}

var _ auth.ConstraintValidator = DiscoverServiceAction{}

func (DiscoverServiceAction) ObjectType() string { return "mod.services.discover_service_action" }

func (DiscoverServiceAction) Grantable() {}

func (a DiscoverServiceAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *DiscoverServiceAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (a DiscoverServiceAction) ApplyConstraints(cs *astral.Bundle) bool {
	return discoveryCovers(cs, a.Service, a.NodeID)
}

func (DiscoverServiceAction) ValidateConstraints(cs *astral.Bundle) error {
	return validateDiscoveryScope(cs)
}

func init() { astral.MustAdd(&DiscoverServiceAction{}) }
