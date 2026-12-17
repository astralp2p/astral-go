package apphost

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// HostedAppAction is the permit of a hosted_app contract: Issuer the hosting
// node, Subject the identity it hosts (an app, a messaging participant or an
// MCP agent), Delegation 0, no constraints. The host is the contract's
// Issuer.
//
// No handler answers the action, so the walk of authority never allows it:
// a node reads the contract to find an identity's host, and the contract lets
// the identity act as nobody.
type HostedAppAction struct {
	auth.Action
}

func (HostedAppAction) ObjectType() string { return "mod.apphost.hosted_app_action" }

func (a HostedAppAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *HostedAppAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a HostedAppAction) ApplyConstraints(cs *astral.Bundle) bool {
	return auth.NoConstraints(cs)
}

func init() {
	astral.MustAdd(&HostedAppAction{})
}
