package user

import (
	"bytes"
	"strings"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

func TestManagementActions_RefuseConstraints(t *testing.T) {
	cs := astral.NewBundle()
	if err := cs.Append(astral.NewString8("x")); err != nil {
		t.Fatal(err)
	}
	for _, a := range []auth.Constrainable{ManageSwarmAction{}, ManageUserDataAction{}} {
		if !a.ApplyConstraints(nil) || a.ApplyConstraints(cs) {
			t.Errorf("%T: constraints are refused, none are allowed", a)
		}
	}
}

func TestPowerAction(t *testing.T) {
	for word, want := range map[string]string{
		"manage_swarm":     ManageSwarmAction{}.ObjectType(),
		"manage_user_data": ManageUserDataAction{}.ObjectType(),
	} {
		if got, ok := PowerAction(word); !ok || got != want {
			t.Errorf("PowerAction(%q) = %q, %v; want %q", word, got, ok, want)
		}
	}
	for _, word := range []string{"", "member", "trusted", "privileged", "Manage_swarm", "mod.user.manage_swarm_action"} {
		if got, ok := PowerAction(word); ok {
			t.Errorf("PowerAction(%q) = %q", word, got)
		}
	}
}

func TestPowerRole(t *testing.T) {
	for word, want := range map[string]string{
		"manage_swarm":     SwarmManagerRole{}.ObjectType(),
		"manage_user_data": SwarmTrustedMemberRole{}.ObjectType(),
	} {
		if got, ok := PowerRole(word); !ok || got != want {
			t.Errorf("PowerRole(%q) = %q, %v; want %q", word, got, ok, want)
		}
	}
	for _, word := range []string{"", "member", "trusted", "Manage_swarm", "mod.user.swarm_manager_role"} {
		if got, ok := PowerRole(word); ok {
			t.Errorf("PowerRole(%q) = %q", word, got)
		}
	}
}

func TestParsePowers(t *testing.T) {
	for list, want := range map[string]string{
		"":                              "",
		"manage_swarm":                  "manage_swarm",
		"manage_user_data":              "manage_user_data",
		"manage_swarm,manage_user_data": "manage_swarm,manage_user_data",
		"manage_user_data,manage_swarm": "manage_swarm,manage_user_data",
	} {
		got, err := ParsePowers(list)
		if err != nil || strings.Join(got, ",") != want {
			t.Errorf("ParsePowers(%q) = %v, %v; want %q", list, got, err, want)
		}
	}
	for _, list := range []string{
		"member", "trusted", "privileged", "manage_swarm,", ",manage_swarm", "manage_swarm,,manage_user_data",
		"manage_swarm manage_user_data", " manage_swarm", "manage_swarm,manage_swarm", "manage_swarm,member",
		"manage_user_data,manage_swarm,manage_user_data",
	} {
		if got, err := ParsePowers(list); err == nil {
			t.Errorf("ParsePowers(%q) = %v", list, got)
		}
	}
}

func TestJoinRequest_Powers(t *testing.T) {
	joiner, carrier := astral.GenerateIdentity(), astral.GenerateIdentity()

	for _, tc := range []struct {
		name   string
		powers string
		valid  bool
		with   string // the part of the signable text that names the powers
	}{
		{"none", "", true, " to join until "},
		{"manage_swarm", "manage_swarm", true, " to join with manage_swarm until "},
		{"both", "manage_swarm,manage_user_data", true, " to join with manage_swarm,manage_user_data until "},
		{"not sorted", "manage_user_data,manage_swarm", false, " to join with invalid powers until "},
		{"twice", "manage_swarm,manage_swarm", false, " to join with invalid powers until "},
		{"a tier", "trusted", false, " to join with invalid powers until "},
		{"the member word", "member", false, " to join with invalid powers until "},
		{"an action type", ManageSwarmAction{}.ObjectType(), false, " to join with invalid powers until "},
		{"empty word", "manage_swarm,", false, " to join with invalid powers until "},
		{"a space", "manage_swarm, manage_user_data", false, " to join with invalid powers until "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := NewJoinRequest(joiner, carrier, tc.powers)
			if got := r.ValidPowers(); got != tc.valid {
				t.Errorf("ValidPowers = %v; want %v", got, tc.valid)
			}
			if !strings.Contains(r.SignableText(), tc.with) {
				t.Errorf("signable text %q lacks %q", r.SignableText(), tc.with)
			}
			if string(r.Powers) != tc.powers {
				t.Errorf("Powers = %q; want %q", r.Powers, tc.powers)
			}
		})
	}

	a := NewJoinRequest(joiner, carrier, "manage_swarm")
	b := NewJoinRequest(joiner, carrier, "")
	b.FiledAt, b.Timeout = a.FiledAt, a.Timeout
	if bytes.Equal(a.SignableHash(), b.SignableHash()) {
		t.Error("the signable hash does not cover Powers")
	}
}
