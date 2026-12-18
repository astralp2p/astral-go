package auth_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
)

func TestRoleCarriesTheActionItIsAskedFor(t *testing.T) {
	actor := astral.GenerateIdentity()
	vfsID := astral.GenerateIdentity()

	role := &user.SwarmMemberRole{}
	role.SetActor(actor)
	role.SetFor(&vfs.ReadAction{VFSID: vfsID, Path: "/a"})

	var buf bytes.Buffer
	if _, err := role.WriteTo(&buf); err != nil {
		t.Fatalf("write: %v", err)
	}

	var back user.SwarmMemberRole
	if _, err := back.ReadFrom(&buf); err != nil {
		t.Fatalf("read: %v", err)
	}
	if !back.Actor().IsEqual(actor) {
		t.Errorf("actor %v; want %v", back.Actor(), actor)
	}
	read, ok := back.AuthorizesFor.(*vfs.ReadAction)
	if !ok || !read.VFSID.IsEqual(vfsID) || read.Path != "/a" {
		t.Errorf("AuthorizesFor %#v; want the vfs read action", back.AuthorizesFor)
	}
}

func TestRoleCarriesTheActionItIsAskedForInJSON(t *testing.T) {
	vfsID := astral.GenerateIdentity()

	role := &user.SwarmMemberRole{}
	role.SetFor(&vfs.ReadAction{VFSID: vfsID, Path: "/a"})

	b, err := json.Marshal(role)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var flat struct{ Nonce, ActorID json.RawMessage }
	if err := json.Unmarshal(b, &flat); err != nil || flat.Nonce == nil || flat.ActorID == nil {
		t.Errorf("%s keeps no Nonce and ActorID at the top level: %v", b, err)
	}

	var back user.SwarmMemberRole
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("unmarshal %s: %v", b, err)
	}
	read, ok := back.AuthorizesFor.(*vfs.ReadAction)
	if !ok || !read.VFSID.IsEqual(vfsID) {
		t.Errorf("AuthorizesFor %#v; want the vfs read action", back.AuthorizesFor)
	}
}

func TestRoleAskedDirectlyCarriesNothing(t *testing.T) {
	role := &user.SwarmManagerRole{RoleCheck: auth.RoleCheck{Check: auth.NewCheck(astral.GenerateIdentity())}}

	var buf bytes.Buffer
	if _, err := role.WriteTo(&buf); err != nil {
		t.Fatalf("write: %v", err)
	}

	var back user.SwarmManagerRole
	if _, err := back.ReadFrom(&buf); err != nil {
		t.Fatalf("read: %v", err)
	}
	if back.AuthorizesFor != nil {
		t.Errorf("AuthorizesFor %#v; want nil", back.AuthorizesFor)
	}
	if back.Id() != role.Id() {
		t.Errorf("nonce %v; want %v", back.Id(), role.Id())
	}
}

func TestRoleAndActionsEvaluateNoConstraintsByDefault(t *testing.T) {
	constrained := astral.NewBundle()
	if err := constrained.Append(astral.NewString8("x")); err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]auth.Constrainable{
		"role":   user.SwarmMemberRole{},
		"action": user.ClaimNodeAction{},
	} {
		if !c.ApplyConstraints(nil) || !c.ApplyConstraints(astral.NewBundle()) {
			t.Errorf("%s refuses an unconstrained clause", name)
		}
		if c.ApplyConstraints(constrained) {
			t.Errorf("%s honours a constrained clause", name)
		}
	}
}

func TestAdoptNodeActionJSONIsFlatAndKeepsEmptyPowers(t *testing.T) {
	want := &user.AdoptNodeAction{Check: auth.NewCheck(astral.GenerateIdentity()), NodeID: astral.GenerateIdentity()}

	b, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var flat struct {
		Nonce, ActorID json.RawMessage
		Powers         []string
	}
	if err := json.Unmarshal(b, &flat); err != nil || flat.Nonce == nil || flat.ActorID == nil || flat.Powers == nil {
		t.Errorf("%s is not flat or marshals empty Powers as null: %v", b, err)
	}

	var got user.AdoptNodeAction
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("unmarshal %s: %v", b, err)
	}
	if got.Id() != want.Id() || !got.NodeID.IsEqual(want.NodeID) || !got.Actor().IsEqual(want.Actor()) {
		t.Errorf("got %#v; want %#v", got, want)
	}
}

func TestRoleClauseWithConstraintsIsRefused(t *testing.T) {
	constraints := astral.NewBundle()
	if err := constraints.Append(astral.NewString8("x")); err != nil {
		t.Fatal(err)
	}
	role := user.SwarmMemberRole{}.ObjectType()

	if err := auth.ValidateClause(&auth.Clause{Type: astral.String8(role)}, false); err != nil {
		t.Errorf("a role clause without constraints: %v", err)
	}
	if err := auth.ValidateClause(&auth.Clause{Type: astral.String8(role), Constraints: constraints}, false); err == nil {
		t.Error("a role clause with constraints passed ValidateClause")
	}
}
