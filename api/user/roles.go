package user

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// SwarmManagerRole is held by an identity that manages the swarm; it also answers for the trusted-member and member roles.
type SwarmManagerRole struct {
	auth.RoleCheck
}

func (SwarmManagerRole) ObjectType() string { return "mod.user.swarm_manager_role" }

func (r SwarmManagerRole) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *SwarmManagerRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r SwarmManagerRole) MarshalJSON() ([]byte, error)  { return astral.Objectify(&r).MarshalJSON() }
func (r *SwarmManagerRole) UnmarshalJSON(b []byte) error { return astral.Objectify(r).UnmarshalJSON(b) }

func (SwarmManagerRole) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// SwarmTrustedMemberRole is held by a swarm member trusted with repository reads; it also answers for the member role.
type SwarmTrustedMemberRole struct {
	auth.RoleCheck
}

func (SwarmTrustedMemberRole) ObjectType() string { return "mod.user.swarm_trusted_member_role" }

func (r SwarmTrustedMemberRole) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *SwarmTrustedMemberRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r SwarmTrustedMemberRole) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *SwarmTrustedMemberRole) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (SwarmTrustedMemberRole) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// SwarmMemberRole is held by a swarm member.
type SwarmMemberRole struct {
	auth.RoleCheck
}

func (SwarmMemberRole) ObjectType() string { return "mod.user.swarm_member_role" }

func (r SwarmMemberRole) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *SwarmMemberRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r SwarmMemberRole) MarshalJSON() ([]byte, error)  { return astral.Objectify(&r).MarshalJSON() }
func (r *SwarmMemberRole) UnmarshalJSON(b []byte) error { return astral.Objectify(r).UnmarshalJSON(b) }

func (SwarmMemberRole) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&SwarmManagerRole{})
	astral.MustAdd(&SwarmTrustedMemberRole{})
	astral.MustAdd(&SwarmMemberRole{})
}
