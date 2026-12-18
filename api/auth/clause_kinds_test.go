package auth_test

import (
	"errors"
	"testing"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/messaging"
	"github.com/astralp2p/astral-go/api/nodes"
	"github.com/astralp2p/astral-go/api/objects"
	"github.com/astralp2p/astral-go/api/services"
	"github.com/astralp2p/astral-go/api/shell"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
)

func constrained(typ string, objects ...astral.Object) *auth.Clause {
	b := astral.NewBundle()
	if err := b.Append(objects...); err != nil {
		panic(err)
	}
	return &auth.Clause{Type: astral.String8(typ), Constraints: b}
}

func TestActionsPassAtAnyDelegationAndRequested(t *testing.T) {
	scope := &services.DiscoveryScope{Rules: []*services.DiscoveryRule{{Services: []astral.String8{"chat"}}}}
	for _, c := range []*auth.Clause{
		constrained(vfs.ReadAction{}.ObjectType(), astral.GenerateIdentity()),
		constrained(vfs.WriteAction{}.ObjectType(), astral.GenerateIdentity()),
		constrained(services.DiscoverServiceAction{}.ObjectType(), scope),
		{Type: astral.String8(objects.ReadObjectAction{}.ObjectType())},
		{Type: astral.String8(objects.SearchObjectAction{}.ObjectType())},
		{Type: astral.String8(auth.RegisterSignerAction{}.ObjectType())},
		{Type: astral.String8(user.AdoptNodeAction{}.ObjectType())},
		{Type: astral.String8(user.SeeSwarmAction{}.ObjectType())},
		{Type: astral.String8(user.ApproveContractRequestAction{}.ObjectType())},
		{Type: astral.String8(nodes.ResolveEndpointsAction{}.ObjectType())},
		{Type: astral.String8(objects.StoreObjectAction{}.ObjectType())},
		{Type: astral.String8(objects.ListRepositoriesAction{}.ObjectType())},
		{Type: astral.String8(vfs.ManageAction{}.ObjectType())},
		{Type: astral.String8(shell.SudoAction{}.ObjectType())},
	} {
		for _, d := range []astral.Uint8{0, 3} {
			c.Delegation = d
			for _, requested := range []bool{false, true} {
				if err := auth.ValidateClause(c, requested); err != nil {
					t.Errorf("%s at delegation %d, requested %v: %v", c.Type, d, requested, err)
				}
			}
		}
	}
}

func TestRolesPassAtDelegationZeroOnly(t *testing.T) {
	for _, r := range []auth.Role{
		&user.SwarmManagerRole{},
		&user.SwarmTrustedMemberRole{},
		&user.SwarmMemberRole{},
		&apphost.HostedIdentityRole{},
		&messaging.HostedMailboxRole{},
		&vfs.OwnerRole{},
	} {
		typ := astral.String8(r.ObjectType())
		if err := auth.ValidateClause(&auth.Clause{Type: typ}, false); err != nil {
			t.Errorf("%s at delegation 0: %v", typ, err)
		}
		if err := auth.ValidateClause(&auth.Clause{Type: typ, Delegation: 1}, false); !errors.Is(err, auth.ErrInvalidClause) {
			t.Errorf("%s at delegation 1: %v, want ErrInvalidClause", typ, err)
		}
		if err := auth.ValidateClause(&auth.Clause{Type: typ}, true); !errors.Is(err, auth.ErrInvalidClause) {
			t.Errorf("%s requested: %v, want ErrInvalidClause", typ, err)
		}
	}
}

func TestConstraintsAnActionTakesNotAreRefused(t *testing.T) {
	for _, a := range []astral.Object{
		&objects.ReadObjectAction{},
		&objects.SearchObjectAction{},
		&objects.StoreObjectAction{},
		&auth.RegisterSignerAction{},
		&user.AdoptNodeAction{},
		&vfs.ManageAction{},
		&shell.SudoAction{},
	} {
		c := constrained(a.ObjectType(), astral.GenerateIdentity())
		if err := auth.ValidateClause(c, false); !errors.Is(err, auth.ErrInvalidClause) {
			t.Errorf("%s: %v, want ErrInvalidClause", a.ObjectType(), err)
		}
		if c.Allows(a.(auth.Authorizable)) {
			t.Errorf("%s: a constrained clause allows the action", a.ObjectType())
		}
	}
}
