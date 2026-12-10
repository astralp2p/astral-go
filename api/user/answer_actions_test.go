package user

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// answerActions returns one of each answer action, for the key of seed 1 and
// sampleRequestID.
func answerActions() []auth.ActionObject {
	_, actor := vectorKey(1)
	req := sampleRequestID()
	return []auth.ActionObject{
		&ApproveAppRegistrationAction{Action: auth.NewAction(actor), RequestID: req},
		&ApproveContractRequestAction{Action: auth.NewAction(actor), RequestID: req},
		&ApproveJoinAction{Action: auth.NewAction(actor), RequestID: req},
		&ApproveExpelAction{Action: auth.NewAction(actor), RequestID: req},
	}
}

// TestAnswerActionObjectTypes pins the type names, which permits name, and
// shows that a permit for one kind approves no other kind and that a
// constrained permit is refused.
func TestAnswerActionObjectTypes(t *testing.T) {
	want := []string{
		"mod.user.approve_app_registration_action",
		"mod.user.approve_contract_request_action",
		"mod.user.approve_join_action",
		"mod.user.approve_expel_action",
	}
	actions := answerActions()
	for i, action := range actions {
		t.Run(want[i], func(t *testing.T) {
			if action.ObjectType() != want[i] {
				t.Fatalf("type is %v", action.ObjectType())
			}
			made := astral.New(want[i])
			if reflect.TypeOf(made) != reflect.TypeOf(action) {
				t.Fatalf("%v makes a %T, want %T", want[i], made, action)
			}

			permit := &auth.Permit{Action: astral.String8(want[i])}
			for _, other := range actions {
				if got := permit.Allows(other); got != (other == action) {
					t.Errorf("a %v permit allows %v: %v", want[i], other.ObjectType(), got)
				}
			}

			narrowed := &auth.Permit{
				Action:      astral.String8(want[i]),
				Constraints: constrained(astral.NewString8("some later narrowing")),
			}
			if narrowed.Allows(action) {
				t.Fatal("a permit carrying a constraint must be refused")
			}
		})
	}
}

func TestAnswerActionsDecodeByTypeName(t *testing.T) {
	for _, sent := range answerActions() {
		t.Run(sent.ObjectType(), func(t *testing.T) {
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
		})
	}
}
