package apphost

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// HostedIdentityRole is held by an identity this node hosts: an app, a messaging participant or an MCP agent.
type HostedIdentityRole struct {
	auth.RoleCheck
}

func (HostedIdentityRole) ObjectType() string { return "mod.apphost.hosted_identity_role" }

func (r HostedIdentityRole) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *HostedIdentityRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r HostedIdentityRole) MarshalJSON() ([]byte, error) { return astral.Objectify(&r).MarshalJSON() }
func (r *HostedIdentityRole) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (HostedIdentityRole) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&HostedIdentityRole{})
}
