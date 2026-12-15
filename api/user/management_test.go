package user

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

func TestNewManagementContract(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	at := astral.Time(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))

	for _, tc := range []struct {
		action string
		word   string
	}{
		{ManageSwarmAction{}.ObjectType(), "manage_swarm"},
		{ManageUserDataAction{}.ObjectType(), "manage_user_data"},
	} {
		t.Run(tc.word, func(t *testing.T) {
			c, err := NewManagementContract(issuer, subject, tc.action, at)
			if err != nil {
				t.Fatal(err)
			}
			if got, ok := ManagementOf(c); !ok || got != tc.action {
				t.Fatalf("ManagementOf = %q, %v; want %q", got, ok, tc.action)
			}
			if IsMembership(c) {
				t.Error("a management contract is no Membership")
			}
			if len(c.Permits) != 1 || c.Permits[0].Delegation != 0 || c.RequestID != nil {
				t.Errorf("want one permit, Delegation 0, nil RequestID: %+v", c)
			}
			if !c.Issuer.IsEqual(issuer) || !c.Subject.IsEqual(subject) || !c.ExpiresAt.Time().Equal(at.Time()) {
				t.Errorf("issuer, subject or expiry not carried: %+v", c)
			}
			if err := auth.ValidatePermit(c.Permits[0]); err != nil {
				t.Errorf("permit invalid: %v", err)
			}
			if !strings.Contains(c.SignableText(), " "+tc.word+" depth 0 until ") {
				t.Errorf("signable text lacks the %s word or depth: %q", tc.word, c.SignableText())
			}

			again, err := NewManagementContract(issuer, subject, tc.action, at)
			if err != nil {
				t.Fatal(err)
			}
			var b1, b2 bytes.Buffer
			c.WriteTo(&b1)
			again.WriteTo(&b2)
			if !bytes.Equal(b1.Bytes(), b2.Bytes()) {
				t.Error("the same arguments built two different bodies")
			}
		})
	}

	for name, bad := range map[string]struct {
		issuer, subject *astral.Identity
		action          string
		at              astral.Time
	}{
		"no issuer":      {nil, subject, ManageSwarmAction{}.ObjectType(), at},
		"no subject":     {issuer, nil, ManageSwarmAction{}.ObjectType(), at},
		"no expiry":      {issuer, subject, ManageSwarmAction{}.ObjectType(), astral.Time{}},
		"the membership": {issuer, subject, MemberAction{}.ObjectType(), at},
		"another action": {issuer, subject, "mod.test.other_action", at},
		"no action":      {issuer, subject, "", at},
	} {
		if _, err := NewManagementContract(bad.issuer, bad.subject, bad.action, bad.at); err == nil {
			t.Errorf("%s: NewManagementContract succeeded", name)
		}
	}
}

func TestManagementOf_RejectsOtherShapes(t *testing.T) {
	cs := astral.NewBundle()
	if err := cs.Append(astral.NewString8("x")); err != nil {
		t.Fatal(err)
	}
	swarm := astral.String8(ManageSwarmAction{}.ObjectType())
	userData := astral.String8(ManageUserDataAction{}.ObjectType())
	for name, c := range map[string]*auth.Contract{
		"nil":          nil,
		"no permit":    {},
		"nil permit":   {Permits: []*auth.Permit{nil}},
		"delegable":    {Permits: []*auth.Permit{{Action: swarm, Delegation: 1}}},
		"constrained":  {Permits: []*auth.Permit{{Action: swarm, Constraints: cs}}},
		"both powers":  {Permits: []*auth.Permit{{Action: swarm}, {Action: userData}}},
		"extra permit": {Permits: []*auth.Permit{{Action: swarm}, {Action: "mod.test.other_action"}}},
		"membership":   {Permits: []*auth.Permit{{Action: astral.String8(MemberAction{}.ObjectType())}}},
		"other action": {Permits: []*auth.Permit{{Action: "mod.test.other_action"}}},
	} {
		if action, ok := ManagementOf(c); ok {
			t.Errorf("%s: ManagementOf = %q", name, action)
		}
	}
}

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

func TestParsePowers(t *testing.T) {
	for list, want := range map[string]string{
		"":                              "",
		"manage_swarm":                  "manage_swarm",
		"manage_user_data":              "manage_user_data",
		"manage_swarm,manage_user_data": "manage_swarm,manage_user_data",
		"manage_user_data,manage_swarm": "manage_user_data,manage_swarm",
	} {
		got, err := ParsePowers(list)
		if err != nil || strings.Join(got, ",") != want {
			t.Errorf("ParsePowers(%q) = %v, %v; want %q", list, got, err, want)
		}
	}
	for _, list := range []string{
		"member", "trusted", "privileged", "manage_swarm,", ",manage_swarm", "manage_swarm,,manage_user_data",
		"manage_swarm manage_user_data", " manage_swarm", "manage_swarm,manage_swarm", "manage_swarm,member",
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
		powers []string
		valid  bool
		with   string // the part of the signable text that names the powers
	}{
		{"none", nil, true, " to join until "},
		{"manage_swarm", []string{"manage_swarm"}, true, " to join with manage_swarm until "},
		{"both", []string{"manage_user_data", "manage_swarm"}, true, " to join with manage_user_data,manage_swarm until "},
		{"twice", []string{"manage_swarm", "manage_swarm"}, false, " to join with invalid powers until "},
		{"a tier", []string{"trusted"}, false, " to join with invalid powers until "},
		{"the member word", []string{"member"}, false, " to join with invalid powers until "},
		{"an action type", []string{ManageSwarmAction{}.ObjectType()}, false, " to join with invalid powers until "},
		{"empty word", []string{""}, false, " to join with invalid powers until "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := NewJoinRequest(joiner, carrier, tc.powers)
			if got := r.ValidPowers(); got != tc.valid {
				t.Errorf("ValidPowers = %v; want %v", got, tc.valid)
			}
			if !strings.Contains(r.SignableText(), tc.with) {
				t.Errorf("signable text %q lacks %q", r.SignableText(), tc.with)
			}
			if len(r.Powers) != len(tc.powers) {
				t.Errorf("Powers = %v; want %v", r.Powers, tc.powers)
			}
		})
	}

	a := NewJoinRequest(joiner, carrier, []string{"manage_swarm"})
	b := NewJoinRequest(joiner, carrier, nil)
	b.FiledAt, b.Timeout = a.FiledAt, a.Timeout
	if bytes.Equal(a.SignableHash(), b.SignableHash()) {
		t.Error("the signable hash does not cover Powers")
	}
}
