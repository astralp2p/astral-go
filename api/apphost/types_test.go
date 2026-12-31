package apphost

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

// roundTrip encodes obj, decodes it into fresh, and requires the second
// encoding to equal the first, in binary and in JSON.
func roundTrip(t *testing.T, obj, fresh, freshJSON astral.Object) {
	t.Helper()

	var first bytes.Buffer
	if _, err := obj.WriteTo(&first); err != nil {
		t.Fatalf("write: %v", err)
	}
	want := append([]byte(nil), first.Bytes()...)
	if _, err := fresh.ReadFrom(&first); err != nil {
		t.Fatalf("read: %v", err)
	}
	var second bytes.Buffer
	if _, err := fresh.WriteTo(&second); err != nil {
		t.Fatalf("rewrite: %v", err)
	}
	if !bytes.Equal(want, second.Bytes()) {
		t.Fatalf("binary round trip changed %s", obj.ObjectType())
	}

	j, err := astral.Objectify(obj).MarshalJSON()
	if err != nil {
		t.Fatalf("marshal json: %v", err)
	}
	if err := astral.Objectify(freshJSON).UnmarshalJSON(j); err != nil {
		t.Fatalf("unmarshal json: %v (%s)", err, j)
	}
	j2, err := astral.Objectify(freshJSON).MarshalJSON()
	if err != nil {
		t.Fatalf("remarshal json: %v", err)
	}
	if !bytes.Equal(j, j2) {
		t.Fatalf("json round trip changed %s:\n%s\n%s", obj.ObjectType(), j, j2)
	}
}

func TestApphostWireTypesRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name             string
		obj, fresh, json astral.Object
	}{
		{
			name:  "register request",
			obj:   &RegisterRequest{Name: "smithd"},
			fresh: &RegisterRequest{}, json: &RegisterRequest{},
		},
		{
			name:  "register request with an icon",
			obj:   &RegisterRequest{Name: "smithd", Icon: astral.Bytes16("icon")},
			fresh: &RegisterRequest{}, json: &RegisterRequest{},
		},
		{
			name:  "app request",
			obj:   vectorAppRequest(),
			fresh: &AppRequest{}, json: &AppRequest{},
		},
		{
			name:  "signed app request",
			obj:   signedAppRequest(t, vectorAppRequest()),
			fresh: &SignedAppRequest{}, json: &SignedAppRequest{},
		},
		{
			name:  "signed app group",
			obj:   &SignedAppGroup{AppGroup: vectorAppGroup(), HostSig: validGroupSig(t)},
			fresh: &SignedAppGroup{}, json: &SignedAppGroup{},
		},
		{
			name:  "app group info",
			obj:   &AppGroupInfo{ID: groupID(t, "group"), Name: "Home wiki", Purpose: "wiki", CreatedBy: worstIdentity(), Members: []*astral.Identity{worstIdentity()}},
			fresh: &AppGroupInfo{}, json: &AppGroupInfo{},
		},
		{
			name:  "signed app group join request",
			obj:   &SignedAppGroupJoinRequest{AppGroupJoinRequest: NewAppGroupJoinRequest(worstIdentity(), groupID(t, "group"))},
			fresh: &SignedAppGroupJoinRequest{}, json: &SignedAppGroupJoinRequest{},
		},
		{
			name:  "app group member role",
			obj:   &AppGroupMemberRole{GroupID: groupID(t, "group")},
			fresh: &AppGroupMemberRole{}, json: &AppGroupMemberRole{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			roundTrip(t, tc.obj, tc.fresh, tc.json)
		})
	}
}

// decodeRegisterRequest decodes in through the binary codec and through the JSON codec.
func decodeRegisterRequest(t *testing.T, in *RegisterRequest) map[string]*RegisterRequest {
	t.Helper()

	var buf bytes.Buffer
	if _, err := in.WriteTo(&buf); err != nil {
		t.Fatalf("write: %v", err)
	}
	bin := &RegisterRequest{}
	if _, err := bin.ReadFrom(&buf); err != nil {
		t.Fatalf("read: %v", err)
	}

	j, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal json: %v", err)
	}
	js := &RegisterRequest{}
	if err := json.Unmarshal(j, js); err != nil {
		t.Fatalf("unmarshal json: %v (%s)", err, j)
	}

	return map[string]*RegisterRequest{"binary": bin, "json": js}
}

func TestApphostObjectTypes(t *testing.T) {
	for want, obj := range map[string]astral.Object{
		"mod.apphost.register_request":   &RegisterRequest{},
		"mod.apphost.app_request":        &AppRequest{},
		"mod.apphost.signed_app_request": &SignedAppRequest{},

		"mod.apphost.app_group":                     &AppGroup{},
		"mod.apphost.signed_app_group":              &SignedAppGroup{},
		"mod.apphost.app_group_info":                &AppGroupInfo{},
		"mod.apphost.app_group_join_request":        &AppGroupJoinRequest{},
		"mod.apphost.signed_app_group_join_request": &SignedAppGroupJoinRequest{},
		"mod.apphost.app_group_member_role":         &AppGroupMemberRole{},
	} {
		if got := obj.ObjectType(); got != want {
			t.Errorf("%T.ObjectType() = %q, want %q", obj, got, want)
		}
	}
}
