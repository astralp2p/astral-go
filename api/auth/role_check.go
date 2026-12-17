package auth

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// RoleCheck is the base struct embedded by every role: mod.auth.role_check.
// AuthorizesFor is the Authorizable the role is asked for; a clause's constraints
// judge the role against it. It is nil when the role is asked directly.
type RoleCheck struct {
	Check
	AuthorizesFor Authorizable
}

func (RoleCheck) ObjectType() string { return "mod.auth.role_check" }

func (r RoleCheck) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *RoleCheck) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r *RoleCheck) SetFor(a Authorizable) { r.AuthorizesFor = a }

// Role is satisfied by every role.
type Role interface {
	Authorizable
	SetFor(Authorizable)
}

func init() { astral.MustAdd(&RoleCheck{}) }
