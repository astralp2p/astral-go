package services

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// DiscoverServiceAction allows the identity to see service offerings that are not
// open. Discovery asks one action per requested service and contributing node.
type DiscoverServiceAction struct {
	auth.Check
	Service astral.String8
	NodeID  *astral.Identity
}

var _ auth.ConstraintValidator = DiscoverServiceAction{}

func (DiscoverServiceAction) ObjectType() string { return "mod.services.discover_service_action" }

func (a DiscoverServiceAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *DiscoverServiceAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

// ApplyConstraints covers the action only when cs holds exactly one
// DiscoveryScope that allows Service on NodeID.
func (a DiscoverServiceAction) ApplyConstraints(cs *astral.Bundle) bool {
	return discoveryCovers(cs, a.Service, a.NodeID)
}

// ValidateConstraints accepts exactly one DiscoveryScope holding at least one
// rule that names at least one service.
func (DiscoverServiceAction) ValidateConstraints(cs *astral.Bundle) error {
	return validateDiscoveryScope(cs)
}

func init() { astral.MustAdd(&DiscoverServiceAction{}) }
