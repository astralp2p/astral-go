package services

import (
	"errors"
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

var errOneDiscoveryScope = errors.New("constraints must hold exactly one discovery scope")
var errScopeNamesNoService = errors.New("discovery scope names no service")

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

// ApplyConstraints covers the action only when cs holds exactly one DiscoveryScope that allows Service on NodeID: an
// unconstrained clause covers nothing.
func (a DiscoverServiceAction) ApplyConstraints(cs *astral.Bundle) bool {
	if cs == nil || len(cs.Objects()) != 1 {
		return false
	}
	scope, ok := cs.Objects()[0].(*DiscoveryScope)
	return ok && scope.Allows(a.Service, a.NodeID)
}

// ValidateConstraints accepts exactly one DiscoveryScope holding at least one rule that names at least one service.
func (DiscoverServiceAction) ValidateConstraints(cs *astral.Bundle) error {
	if cs == nil || len(cs.Objects()) != 1 {
		return errOneDiscoveryScope
	}
	scope, ok := cs.Objects()[0].(*DiscoveryScope)
	if !ok || scope == nil {
		return errOneDiscoveryScope
	}
	for _, rule := range scope.Rules {
		if rule != nil && len(rule.Services) > 0 {
			return nil
		}
	}
	return errScopeNamesNoService
}

func init() { astral.MustAdd(&DiscoverServiceAction{}) }
