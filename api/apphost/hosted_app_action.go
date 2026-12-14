package apphost

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// HostedAppAction asks whether Host hosts Actor, an app: whether Host issued
// Actor an active hosted_app contract. That contract has Issuer the node,
// Subject the app, and one permit for this action with Delegation 0 and no
// constraints; both parties sign it. Its signable text reads
// "<node> grants <app> hosted_app depth 0 until <t>".
//
// A peer asks it before it admits a query the node relays for the app. The
// walk starts at the app, the contract's Subject, and re-enters as the
// contract's Issuer. The root rule (astrald authmod.ChainIssuer) allows only
// when that issuer equals Host, so the contract never lets the app act as the
// node: it is the node's attestation that it hosts the app, not a delegation
// of the node's power.
//
// No contract request may ask for the permit: only the host issues it, when it
// mints or registers the app.
//
// The action evaluates no constraints, so a permit with constraints is
// refused.
type HostedAppAction struct {
	auth.Action                  // Actor: the app, the relayed caller
	Host        *astral.Identity // the node that must be the contract's Issuer
}

func (HostedAppAction) ObjectType() string { return "mod.apphost.hosted_app_action" }

// PermitWord names the permit in a contract's signable text.
func (HostedAppAction) PermitWord() string { return "hosted_app" }

func (a HostedAppAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *HostedAppAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a HostedAppAction) ApplyConstraints(cs *astral.Bundle) bool { return noConstraints(cs) }

func init() {
	astral.MustAdd(&HostedAppAction{})
}
