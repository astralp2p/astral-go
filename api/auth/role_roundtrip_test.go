package auth_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/messaging"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
)

func binaryOf(t *testing.T, o astral.Object) []byte {
	t.Helper()
	var buf bytes.Buffer
	if _, err := o.WriteTo(&buf); err != nil {
		t.Fatalf("write %T: %v", o, err)
	}
	return buf.Bytes()
}

func roundTripCases(t *testing.T) []struct {
	name   string
	role   auth.Role
	fresh  func() auth.Role
	action auth.Authorizable
} {
	actor := astral.GenerateIdentity()
	vfsID := astral.GenerateIdentity()
	nodeID := astral.GenerateIdentity()
	mailboxID := astral.GenerateIdentity()
	requestID := &astral.ObjectID{Size: 7}
	requestID.Hash[0] = 1

	return []struct {
		name   string
		role   auth.Role
		fresh  func() auth.Role
		action auth.Authorizable
	}{
		{"SwarmManagerRole", &user.SwarmManagerRole{}, func() auth.Role { return &user.SwarmManagerRole{} },
			&user.AdoptNodeAction{Check: auth.NewCheck(actor), NodeID: nodeID, Powers: []astral.String8{"manage_swarm"}}},
		{"SwarmTrustedMemberRole", &user.SwarmTrustedMemberRole{}, func() auth.Role { return &user.SwarmTrustedMemberRole{} },
			&vfs.WriteAction{Check: auth.NewCheck(actor), VFSID: vfsID, Path: "/w"}},
		{"SwarmMemberRole", &user.SwarmMemberRole{}, func() auth.Role { return &user.SwarmMemberRole{} },
			&vfs.ReadAction{Check: auth.NewCheck(actor), VFSID: vfsID, Path: "/r"}},
		{"HostedIdentityRole", &apphost.HostedIdentityRole{}, func() auth.Role { return &apphost.HostedIdentityRole{} },
			&apphost.ApproveAppRegistrationAction{Check: auth.NewCheck(actor), RequestID: requestID}},
		{"HostedMailboxRole", &messaging.HostedMailboxRole{}, func() auth.Role { return &messaging.HostedMailboxRole{} },
			&messaging.ReadMailboxAction{Check: auth.NewCheck(actor), MailboxID: mailboxID}},
		{"OwnerRole", &vfs.OwnerRole{}, func() auth.Role { return &vfs.OwnerRole{} },
			&vfs.ReadAction{Check: auth.NewCheck(actor), VFSID: vfsID, Path: "/o"}},
	}
}

// A role keeps the Nonce and ActorID of the action it carries through JSON, in the flat shape the action has at top level.
func TestRoleCarryingAnActionRoundTripsThroughJSON(t *testing.T) {
	for _, tc := range roundTripCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			tc.role.SetActor(astral.GenerateIdentity())
			tc.role.SetFor(tc.action)

			b, err := json.Marshal(tc.role)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			var env struct {
				AuthorizesFor struct {
					Type   string
					Object map[string]json.RawMessage
				}
			}
			if err := json.Unmarshal(b, &env); err != nil {
				t.Fatalf("envelope of %s: %v", b, err)
			}
			if _, nested := env.AuthorizesFor.Object["Check"]; nested {
				t.Errorf("action nests its Check: %s", b)
			}
			if env.AuthorizesFor.Object["Nonce"] == nil || env.AuthorizesFor.Object["ActorID"] == nil {
				t.Errorf("action keeps no Nonce and ActorID beside its fields: %s", b)
			}

			// The action inside the role has the shape the action has alone.
			alone, err := json.Marshal(tc.action)
			if err != nil {
				t.Fatalf("marshal action: %v", err)
			}
			inside, err := json.Marshal(env.AuthorizesFor.Object)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonEqual(t, inside, alone) {
				t.Errorf("action inside the role is %s; alone it is %s", inside, alone)
			}

			back := tc.fresh()
			if err := json.Unmarshal(b, back); err != nil {
				t.Fatalf("unmarshal %s: %v", b, err)
			}
			if !bytes.Equal(binaryOf(t, back), binaryOf(t, tc.role)) {
				t.Errorf("role changed in a JSON round trip: %s", b)
			}
			carried, _ := reflect.ValueOf(back).Elem().FieldByName("AuthorizesFor").Interface().(auth.Authorizable)
			if carried == nil || carried.Id() != tc.action.Id() || !carried.Actor().IsEqual(tc.action.Actor()) {
				t.Errorf("decoded action %#v; want %#v", carried, tc.action)
			}
		})
	}
}

func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatalf("%s: %v", b, err)
	}
	return reflect.DeepEqual(x, y)
}

// The binary form of a role carrying an action survives a round trip.
func TestRoleCarryingAnActionRoundTripsThroughBinary(t *testing.T) {
	for _, tc := range roundTripCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			tc.role.SetActor(astral.GenerateIdentity())
			tc.role.SetFor(tc.action)

			wire := binaryOf(t, tc.role)

			back := tc.fresh()
			if _, err := back.ReadFrom(bytes.NewReader(wire)); err != nil {
				t.Fatalf("read: %v", err)
			}
			if !bytes.Equal(binaryOf(t, back), wire) {
				t.Error("role changed in a binary round trip")
			}
		})
	}
}
