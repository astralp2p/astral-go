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

// note: a role's word is its power word (PowerRole), so a signer sees the power the join asked for.
func (SwarmManagerRole) ClauseWord() string { return "manage_swarm" }

func (r SwarmManagerRole) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *SwarmManagerRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

// SwarmTrustedMemberRole is held by a swarm member trusted with repository reads; it also answers for the member role.
type SwarmTrustedMemberRole struct {
	auth.RoleCheck
}

func (SwarmTrustedMemberRole) ObjectType() string { return "mod.user.swarm_trusted_member_role" }

func (SwarmTrustedMemberRole) ClauseWord() string { return "manage_user_data" }

func (SwarmTrustedMemberRole) ChainRoot() {}

func (r SwarmTrustedMemberRole) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *SwarmTrustedMemberRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

// SwarmMemberRole is held by a swarm member.
type SwarmMemberRole struct {
	auth.RoleCheck
}

func (SwarmMemberRole) ObjectType() string { return "mod.user.swarm_member_role" }

func (SwarmMemberRole) ClauseWord() string { return "member" }

func (r SwarmMemberRole) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *SwarmMemberRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

// powerRoles are the roles a power word names, the highest first.
var powerRoles = []string{SwarmManagerRole{}.ObjectType(), SwarmTrustedMemberRole{}.ObjectType()}

// PowerRole returns the role a power word names: manage_swarm names swarm_manager_role and manage_user_data names
// swarm_trusted_member_role.
func PowerRole(word string) (role string, ok bool) {
	switch word {
	case SwarmManagerRole{}.ClauseWord():
		return SwarmManagerRole{}.ObjectType(), true
	case SwarmTrustedMemberRole{}.ClauseWord():
		return SwarmTrustedMemberRole{}.ObjectType(), true
	}
	return "", false
}

func init() {
	astral.MustAdd(&SwarmManagerRole{})
	astral.MustAdd(&SwarmTrustedMemberRole{})
	astral.MustAdd(&SwarmMemberRole{})
}
