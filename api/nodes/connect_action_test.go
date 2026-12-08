package nodes

import (
	"bytes"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

func TestConnectActionRoundTrip(t *testing.T) {
	for name, sent := range map[string]*ConnectAction{
		"named actor": {Action: auth.NewAction(astral.GenerateIdentity())},
		"zero value":  {},
	} {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			if _, err := sent.WriteTo(&buf); err != nil {
				t.Fatalf("write: %v", err)
			}

			var got ConnectAction
			if _, err := got.ReadFrom(&buf); err != nil {
				t.Fatalf("read: %v", err)
			}

			if got.Nonce != sent.Nonce {
				t.Fatalf("nonce: got %v, want %v", got.Nonce, sent.Nonce)
			}
			if !got.Actor().IsEqual(sent.Actor()) {
				t.Fatalf("actor: got %v, want %v", got.Actor(), sent.Actor())
			}
		})
	}
}

// TestConnectActionRefusesConstrainedPermits is the safety bar: constraints
// are not evaluated, so a permit that carries one must be refused rather than
// honoured in full.
func TestConnectActionRefusesConstrainedPermits(t *testing.T) {
	action := &ConnectAction{}

	plain := &auth.Permit{Action: astral.String8(action.ObjectType())}
	if !plain.Allows(action) {
		t.Fatal("an unconstrained permit must allow the action")
	}

	constraints := astral.NewBundle()
	if err := constraints.Append(astral.NewError("any constraint at all")); err != nil {
		t.Fatalf("append constraint: %v", err)
	}
	narrowed := &auth.Permit{Action: astral.String8(action.ObjectType()), Constraints: constraints}
	if narrowed.Allows(action) {
		t.Fatal("a permit carrying a constraint must be refused")
	}
}

// TestConnectActionIsNotAdminNetwork pins the split: neither permit carries
// the other's authority.
func TestConnectActionIsNotAdminNetwork(t *testing.T) {
	connect := &auth.Permit{Action: astral.String8(ConnectAction{}.ObjectType())}
	if connect.Allows(&auth.AdminNetworkAction{}) {
		t.Fatal("a connect permit must not allow admin_network")
	}

	admin := &auth.Permit{Action: astral.String8(auth.AdminNetworkAction{}.ObjectType())}
	if admin.Allows(&ConnectAction{}) {
		t.Fatal("an admin_network permit must not allow connect")
	}
}

func TestConnectActionIsRegistered(t *testing.T) {
	if _, ok := astral.New(ConnectAction{}.ObjectType()).(*ConnectAction); !ok {
		t.Fatal("mod.nodes.connect_action is not registered")
	}
}
