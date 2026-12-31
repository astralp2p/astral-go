package apphost

import (
	"errors"
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

var errNamesNoGroup = errors.New("constraints must hold the object ID of one app group, and nothing else")

// AppGroupMemberRole is held by an app that is a member of the app group GroupID. Its clause always carries one
// constraint, the ID of the group.
type AppGroupMemberRole struct {
	auth.RoleCheck
	GroupID *astral.ObjectID
}

// appGroupMemberRoleJSON keeps every field at the top level, as every other role does.
type appGroupMemberRoleJSON struct {
	Nonce         astral.Nonce
	ActorID       *astral.Identity
	AuthorizesFor auth.Authorizable
	GroupID       *astral.ObjectID
}

func (AppGroupMemberRole) ObjectType() string { return "mod.apphost.app_group_member_role" }

func (AppGroupMemberRole) ClauseWord() string { return "app_group_member" }

func (r AppGroupMemberRole) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *AppGroupMemberRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r AppGroupMemberRole) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&appGroupMemberRoleJSON{r.Nonce, r.ActorID, r.AuthorizesFor, r.GroupID}).MarshalJSON()
}

func (r *AppGroupMemberRole) UnmarshalJSON(b []byte) error {
	var j appGroupMemberRoleJSON
	if err := astral.Objectify(&j).UnmarshalJSON(b); err != nil {
		return err
	}
	*r = AppGroupMemberRole{auth.RoleCheck{Check: auth.Check{Nonce: j.Nonce, ActorID: j.ActorID}, AuthorizesFor: j.AuthorizesFor}, j.GroupID}
	return nil
}

// ApplyConstraints allows the role for the one group the bundle names. A nil or empty bundle allows none.
func (r AppGroupMemberRole) ApplyConstraints(cs *astral.Bundle) bool {
	group := constrainedGroup(cs)
	return group != nil && r.GroupID != nil && group.IsEqual(r.GroupID)
}

func (AppGroupMemberRole) ValidateConstraints(cs *astral.Bundle) error {
	if constrainedGroup(cs) == nil {
		return errNamesNoGroup
	}
	return nil
}

// constrainedGroup returns the group that cs names, or nil when cs holds anything but one non-zero object ID.
func constrainedGroup(cs *astral.Bundle) *astral.ObjectID {
	if cs == nil || len(cs.Objects()) != 1 {
		return nil
	}
	id, ok := cs.Objects()[0].(*astral.ObjectID)
	if !ok || id.IsZero() {
		return nil
	}
	return id
}

func init() { astral.MustAdd(&AppGroupMemberRole{}) }
