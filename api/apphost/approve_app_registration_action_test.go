package apphost

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
)

// sampleRequestID stands in for the entry ID of a stored signed request.
func sampleRequestID() *astral.ObjectID {
	id := &astral.ObjectID{Size: 77}
	copy(id.Hash[:], bytes.Repeat([]byte{0x5a}, 32))
	return id
}

func sampleApproveAppRegistration(actor *astral.Identity) *ApproveAppRegistrationAction {
	return &ApproveAppRegistrationAction{Action: auth.NewAction(actor), RequestID: sampleRequestID()}
}

// TestApproveAppRegistrationActionObjectType pins the type name, which
// permits name, and shows that a permit for the registration kind approves no
// other kind, that a permit for another kind does not approve it, and that a
// constrained permit is refused.
func TestApproveAppRegistrationActionObjectType(t *testing.T) {
	const want = "mod.apphost.approve_app_registration_action"
	_, actor := vectorKey(1)
	action := sampleApproveAppRegistration(actor)
	if action.ObjectType() != want {
		t.Fatalf("type is %v", action.ObjectType())
	}
	if made := astral.New(want); reflect.TypeOf(made) != reflect.TypeOf(action) {
		t.Fatalf("%v makes a %T, want %T", want, made, action)
	}

	req := sampleRequestID()
	actions := []auth.ActionObject{
		action,
		&user.ApproveContractRequestAction{Action: auth.NewAction(actor), RequestID: req},
		&user.ApproveJoinAction{Action: auth.NewAction(actor), RequestID: req},
		&user.ApproveExpelAction{Action: auth.NewAction(actor), RequestID: req},
	}
	for _, kind := range actions {
		permit := &auth.Permit{Action: astral.String8(kind.ObjectType())}
		for _, other := range actions {
			if got := permit.Allows(other); got != (other == kind) {
				t.Errorf("a %v permit allows %v: %v", kind.ObjectType(), other.ObjectType(), got)
			}
		}
	}

	constraints := astral.NewBundle()
	if err := constraints.Append(astral.NewString8("some later narrowing")); err != nil {
		t.Fatal(err)
	}
	narrowed := &auth.Permit{Action: want, Constraints: constraints}
	if narrowed.Allows(action) {
		t.Fatal("a permit carrying a constraint must be refused")
	}
}

func TestApproveAppRegistrationActionDecodesByTypeName(t *testing.T) {
	_, actor := vectorKey(1)
	sent := sampleApproveAppRegistration(actor)
	data, err := astral.EncodeBytes(sent)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	obj, _, err := astral.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !reflect.DeepEqual(obj, sent) {
		t.Fatalf("decoded %#v, want %#v", obj, sent)
	}
	got := obj.(auth.ActionObject)
	if got.Id() != sent.Id() || !got.Actor().IsEqual(sent.Actor()) {
		t.Fatalf("nonce or actor changed: %v %v", got.Id(), got.Actor())
	}
}
