package apphost

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
)

func vectorAppGroup() *AppGroup {
	_, host := vectorKey(1)
	_, app := vectorKey(2)
	return &AppGroup{Host: host, CreatedBy: app, CreatedAt: astral.Time(timeWithNanos()), Name: "Domowa wiki żółw", Purpose: "wiki"}
}

func groupID(t *testing.T, content string) *astral.ObjectID {
	t.Helper()
	id, err := astral.ResolveObjectID(astral.NewString8(content))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func bundleOf(t *testing.T, objects ...astral.Object) *astral.Bundle {
	t.Helper()
	b := astral.NewBundle()
	if err := b.Append(objects...); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestAppGroupValidBody(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate func(g *AppGroup)
		want   bool
	}{
		"valid":                       {func(g *AppGroup) {}, true},
		"no host":                     {func(g *AppGroup) { g.Host = nil }, false},
		"no creator":                  {func(g *AppGroup) { g.CreatedBy = nil }, false},
		"no name":                     {func(g *AppGroup) { g.Name = "" }, false},
		"the longest name":            {func(g *AppGroup) { g.Name = astral.String8(strings.Repeat("a", MaxAppGroupName)) }, true},
		"a name too long":             {func(g *AppGroup) { g.Name = astral.String8(strings.Repeat("a", MaxAppGroupName+1)) }, false},
		"a name with a space at end":  {func(g *AppGroup) { g.Name = "Home wiki " }, false},
		"a name with a control byte":  {func(g *AppGroup) { g.Name = "Home\nwiki" }, false},
		"a name that is not UTF-8":    {func(g *AppGroup) { g.Name = "Home\xff" }, false},
		"no purpose":                  {func(g *AppGroup) { g.Purpose = "" }, false},
		"the longest purpose":         {func(g *AppGroup) { g.Purpose = astral.String8(strings.Repeat("a", MaxAppGroupPurpose)) }, true},
		"a purpose too long":          {func(g *AppGroup) { g.Purpose = astral.String8(strings.Repeat("a", MaxAppGroupPurpose+1)) }, false},
		"a purpose with a capital":    {func(g *AppGroup) { g.Purpose = "Wiki" }, false},
		"a purpose with a separator":  {func(g *AppGroup) { g.Purpose = "wiki.notes_v2-x" }, true},
		"a purpose with invalid UTF8": {func(g *AppGroup) { g.Purpose = "wiki\xff" }, false},
	} {
		t.Run(name, func(t *testing.T) {
			g := vectorAppGroup()
			tc.mutate(g)
			if got := g.ValidBody(); got != tc.want {
				t.Errorf("ValidBody() = %v; want %v", got, tc.want)
			}
		})
	}
}

// A signed body's text is printable ASCII and fits a Coldcard with the hash prefix, whatever the fields hold.
func TestAppGroupSignableTexts(t *testing.T) {
	g := &AppGroup{Host: worstIdentity(), CreatedBy: worstIdentity(), Name: "żółw", Purpose: astral.String8(strings.Repeat("z", MaxAppGroupPurpose))}
	r := &AppGroupJoinRequest{FiledBy: worstIdentity(), GroupID: groupID(t, "group")}
	r.GroupID.Size = 1<<64 - 1
	for _, text := range []string{
		signableLine(t, g, g.SignableText()),
		signableLine(t, r, r.SignableText()),
	} {
		if len(text) > 240 || strings.ContainsFunc(text, func(r rune) bool { return r < 0x20 || r > 0x7e }) {
			t.Errorf("%d bytes: %q; want at most 240 of printable ASCII", len(text), text)
		}
	}
	g.Purpose = "\n"
	if text := g.SignableText(); !strings.HasSuffix(text, "with purpose invalid") {
		t.Errorf("SignableText() = %q; want the invalid purpose hidden", text)
	}
	if text := (&AppGroupJoinRequest{}).SignableText(); !strings.HasSuffix(text, "app group none") {
		t.Errorf("SignableText() = %q; want no group shown as none", text)
	}
}

func TestAppGroupJoinRequestValidBody(t *testing.T) {
	_, app := vectorKey(1)
	for name, tc := range map[string]struct {
		mutate func(r *AppGroupJoinRequest)
		want   bool
	}{
		"valid":                  {func(r *AppGroupJoinRequest) {}, true},
		"no app":                 {func(r *AppGroupJoinRequest) { r.FiledBy = nil }, false},
		"no group":               {func(r *AppGroupJoinRequest) { r.GroupID = nil }, false},
		"a zero group":           {func(r *AppGroupJoinRequest) { r.GroupID = &astral.ObjectID{} }, false},
		"a timeout past 1 hour":  {func(r *AppGroupJoinRequest) { r.Timeout = astral.Time(r.FiledAt.Time().Add(user.RequestTimeout + 1)) }, false},
		"a timeout when filed":   {func(r *AppGroupJoinRequest) { r.Timeout = r.FiledAt }, false},
		"a timeout in a second ": {func(r *AppGroupJoinRequest) { r.Timeout = astral.Time(r.FiledAt.Time().Add(time.Second)) }, true},
	} {
		t.Run(name, func(t *testing.T) {
			r := NewAppGroupJoinRequest(app, groupID(t, "group"))
			tc.mutate(r)
			if got := r.ValidBody(); got != tc.want {
				t.Errorf("ValidBody() = %v; want %v", got, tc.want)
			}
		})
	}
}

// The clause of the role is valid only with one group as its constraint, is never requested, and allows the role for
// that group alone.
func TestAppGroupMemberClause(t *testing.T) {
	home, work := groupID(t, "home"), groupID(t, "work")
	_, app := vectorKey(1)
	typ := astral.String8(AppGroupMemberRole{}.ObjectType())
	for name, tc := range map[string]struct {
		constraints *astral.Bundle
		valid       bool
	}{
		"one group":         {bundleOf(t, home), true},
		"no constraints":    {nil, false},
		"an empty bundle":   {astral.NewBundle(), false},
		"two groups":        {bundleOf(t, home, work), false},
		"the zero ID":       {bundleOf(t, &astral.ObjectID{}), false},
		"another type":      {bundleOf(t, app), false},
		"a group and other": {bundleOf(t, home, app), false},
	} {
		t.Run(name, func(t *testing.T) {
			c := &auth.Clause{Type: typ, Constraints: tc.constraints}
			if err := auth.ValidateClause(c, false); (err == nil) != tc.valid {
				t.Errorf("ValidateClause: %v; want valid %v", err, tc.valid)
			}
			if auth.ValidateClause(c, true) == nil {
				t.Error("a requested role clause is valid; want it refused")
			}
			if got := c.Allows(&AppGroupMemberRole{GroupID: home}); got != tc.valid {
				t.Errorf("Allows the role for its group = %v; want %v", got, tc.valid)
			}
			if c.Allows(&AppGroupMemberRole{GroupID: work}) || c.Allows(&AppGroupMemberRole{}) {
				t.Error("allows the role for another group, or for none")
			}
		})
	}
	if auth.ValidateClause(&auth.Clause{Type: typ, Constraints: bundleOf(t, home), Delegation: 1}, false) == nil {
		t.Error("a delegable role clause is valid; want it refused")
	}
}

// The role keeps GroupID in JSON, which the codec promoted from RoleCheck would drop.
func TestAppGroupMemberRoleJSONKeepsTheGroup(t *testing.T) {
	_, app := vectorKey(1)
	want := &AppGroupMemberRole{RoleCheck: auth.RoleCheck{Check: auth.NewCheck(app)}, GroupID: groupID(t, "home")}
	b, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got AppGroupMemberRole
	if err = json.Unmarshal(b, &got); err != nil {
		t.Fatalf("decode %s: %v", b, err)
	}
	if got.GroupID == nil || !got.GroupID.IsEqual(want.GroupID) || !got.ActorID.IsEqual(app) || got.Nonce != want.Nonce {
		t.Errorf("got %+v from %s; want %+v", got, b, want)
	}
}

// The text of a contract that admits an app to a group names the clause.
func TestAppGroupMemberContractText(t *testing.T) {
	c := &auth.Contract{Issuer: worstIdentity(), Subject: worstIdentity(), Clauses: []*auth.Clause{{
		Type: astral.String8(AppGroupMemberRole{}.ObjectType()), Constraints: bundleOf(t, groupID(t, "home")),
	}}}
	if text := c.SignableText(); !strings.Contains(text, " app_group_member depth 0 ") {
		t.Errorf("SignableText() = %q; want app_group_member", text)
	}
}

func validGroupSig(t *testing.T) *crypto.Signature {
	t.Helper()
	priv, _ := vectorKey(1)
	return signHash(t, priv, vectorAppGroup())
}
