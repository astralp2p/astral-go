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

func TestGrantableActionsPass(t *testing.T) {
	scope := &services.DiscoveryScope{Rules: []*services.DiscoveryRule{{Services: []astral.String8{"chat"}}}}
	for _, c := range []*auth.Clause{
		constrained(vfs.ReadAction{}.ObjectType(), astral.GenerateIdentity()),
		constrained(vfs.WriteAction{}.ObjectType(), astral.GenerateIdentity()),
		{Type: astral.String8(objects.ReadObjectAction{}.ObjectType())},
		{Type: astral.String8(objects.SearchObjectAction{}.ObjectType())},
		{Type: astral.String8(auth.RegisterSignerAction{}.ObjectType())},
		constrained(services.DiscoverServiceAction{}.ObjectType(), scope),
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

func TestOtherActionsAreRefused(t *testing.T) {
	for _, a := range []astral.Object{
		&user.AdoptNodeAction{},
		&user.SeeSwarmAction{},
		&user.ApproveContractRequestAction{},
		&nodes.ResolveEndpointsAction{},
		&objects.StoreObjectAction{},
		&objects.ListRepositoriesAction{},
		&vfs.ManageAction{},
		&shell.SudoAction{},
		&auth.SudoAction{},
		&auth.StoreObjectsAction{},
		&auth.ServeObjectsAction{},
		&auth.AdminNetworkAction{},
		&apphost.HostedAppAction{},
		&user.MemberAction{},
		&nodes.ConnectAction{},
	} {
		if err := auth.ValidateClause(&auth.Clause{Type: astral.String8(a.ObjectType())}, false); !errors.Is(err, auth.ErrInvalidClause) {
			t.Errorf("%s: %v, want ErrInvalidClause", a.ObjectType(), err)
		}
	}
}
