package user

import (
	"bytes"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

func constrained(objects ...astral.Object) *astral.Bundle {
	bundle := astral.NewBundle()
	for _, o := range objects {
		if err := bundle.Append(o); err != nil {
			panic(err)
		}
	}
	return bundle
}

func TestSeeSwarmActionRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	sent := &SeeSwarmAction{Action: auth.NewAction(nil)}

	if _, err := sent.WriteTo(&buf); err != nil {
		t.Fatalf("write: %v", err)
	}

	var got SeeSwarmAction
	if _, err := got.ReadFrom(&buf); err != nil {
		t.Fatalf("read: %v", err)
	}

	if got.Nonce != sent.Nonce {
		t.Fatalf("nonce: got %v, want %v", got.Nonce, sent.Nonce)
	}
}

func TestAdminSwarmActionRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name string
		a    *AdminSwarmAction
	}{
		{"membership call", &AdminSwarmAction{Action: auth.NewAction(nil), Subject: &astral.Identity{}}},
		{"neither noun", &AdminSwarmAction{Action: auth.NewAction(nil)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if _, err := tc.a.WriteTo(&buf); err != nil {
				t.Fatalf("write: %v", err)
			}

			var got AdminSwarmAction
			if _, err := got.ReadFrom(&buf); err != nil {
				t.Fatalf("read: %v", err)
			}

			if got.Nonce != tc.a.Nonce {
				t.Fatalf("nonce: got %v, want %v", got.Nonce, tc.a.Nonce)
			}
		})
	}
}

func TestAdoptNodeActionRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	sent := &AdoptNodeAction{Action: auth.NewAction(astral.GenerateIdentity()), Subject: astral.GenerateIdentity()}
	if _, err := sent.WriteTo(&buf); err != nil {
		t.Fatalf("write: %v", err)
	}

	var got AdoptNodeAction
	if _, err := got.ReadFrom(&buf); err != nil {
		t.Fatalf("read: %v", err)
	}
	if got.Nonce != sent.Nonce || !got.Actor().IsEqual(sent.Actor()) || !got.Subject.IsEqual(sent.Subject) {
		t.Fatalf("round trip = %+v; want %+v", got, sent)
	}
	if got.ObjectType() != "mod.user.adopt_node_action" {
		t.Fatalf("ObjectType = %q", got.ObjectType())
	}
}

// TestManagementActionsRoundTrip shows each management action survives its
// codec, nonce included.
func TestManagementActionsRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name string
		sent interface {
			auth.ActionObject
			WriteTo(io.Writer) (int64, error)
		}
		got interface {
			auth.ActionObject
			ReadFrom(io.Reader) (int64, error)
		}
	}{
		{"manage_swarm", &ManageSwarmAction{Action: auth.NewAction(astral.GenerateIdentity())}, &ManageSwarmAction{}},
		{"manage_user_data", &ManageUserDataAction{Action: auth.NewAction(astral.GenerateIdentity())}, &ManageUserDataAction{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if _, err := tc.sent.WriteTo(&buf); err != nil {
				t.Fatalf("write: %v", err)
			}
			if _, err := tc.got.ReadFrom(&buf); err != nil {
				t.Fatalf("read: %v", err)
			}
			sentID, _ := astral.ResolveObjectID(tc.sent)
			gotID, _ := astral.ResolveObjectID(tc.got)
			if sentID == nil || gotID == nil || *sentID != *gotID {
				t.Fatalf("%s changed across a round trip", tc.name)
			}
		})
	}
}

// The permit words are what a Coldcard shows in a management contract; a
// rename changes every signable text, so it must be deliberate.
func TestManagementPermitWords(t *testing.T) {
	for _, tc := range []struct {
		action auth.PermitWorder
		want   string
	}{
		{MemberAction{}, "member"},
		{ManageSwarmAction{}, "manage_swarm"},
		{ManageUserDataAction{}, "manage_user_data"},
	} {
		if got := tc.action.PermitWord(); got != tc.want {
			t.Errorf("%T PermitWord = %q; want %q", tc.action, got, tc.want)
		}
		if len(tc.want) > auth.MaxPermitWordLen {
			t.Errorf("%q is longer than auth.MaxPermitWordLen", tc.want)
		}
	}
	if ManagementActions[0] != (ManageSwarmAction{}).ObjectType() ||
		ManagementActions[1] != (ManageUserDataAction{}).ObjectType() || len(ManagementActions) != 2 {
		t.Errorf("ManagementActions = %v", ManagementActions)
	}
}

// TestSwarmActionsRefuseConstrainedPermits is the deferral bar: no action here
// evaluates a constraint, and an action that does not evaluate one is permitted
// regardless of it — so a permit its issuer narrowed must be refused outright
// rather than honoured in full.
func TestSwarmActionsRefuseConstrainedPermits(t *testing.T) {
	for _, tc := range []struct {
		name   string
		action auth.ActionObject
	}{
		{"see_swarm", &SeeSwarmAction{}},
		{"admin_swarm", &AdminSwarmAction{}},
		{"member", &MemberAction{}},
		{"manage_swarm", &ManageSwarmAction{}},
		{"manage_user_data", &ManageUserDataAction{}},
		{"adopt_node", &AdoptNodeAction{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unconstrained := &auth.Permit{Action: astral.String8(tc.action.ObjectType())}
			if !unconstrained.Allows(tc.action) {
				t.Fatal("an unconstrained permit must allow its own action")
			}

			narrowed := &auth.Permit{
				Action:      astral.String8(tc.action.ObjectType()),
				Constraints: constrained(astral.NewString8("some later narrowing")),
			}
			if narrowed.Allows(tc.action) {
				t.Fatal("a permit carrying a constraint this action cannot evaluate must be refused")
			}
		})
	}
}

// TestSwarmActionsAreDistinct guards the consolidation: a read permit must not
// carry the authority to change the swarm.
func TestSwarmActionsAreDistinct(t *testing.T) {
	see := &auth.Permit{Action: astral.String8(SeeSwarmAction{}.ObjectType())}

	if see.Allows(&AdminSwarmAction{}) {
		t.Fatal("a see_swarm permit must not allow admin_swarm")
	}

	admin := &auth.Permit{Action: astral.String8(AdminSwarmAction{}.ObjectType())}

	if admin.Allows(&SeeSwarmAction{}) {
		t.Fatal("an admin_swarm permit must not allow see_swarm")
	}

	// A permit allows its own action alone: membership grants no management
	// power, one management power never carries the other, and neither is a
	// membership, swarm administration or adoption by itself. user.adopt asks
	// adopt_node, which no admin_swarm permit covers.
	actions := []auth.ActionObject{
		&MemberAction{}, &ManageSwarmAction{}, &ManageUserDataAction{}, &AdminSwarmAction{},
		&SeeSwarmAction{}, &AdoptNodeAction{},
	}
	for _, held := range actions[:4] {
		p := &auth.Permit{Action: astral.String8(held.ObjectType())}
		for _, asked := range actions {
			if asked.ObjectType() != held.ObjectType() && p.Allows(asked) {
				t.Errorf("a %s permit allows %s", held.ObjectType(), asked.ObjectType())
			}
		}
	}
}
