package user

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

func TestInfo_BinaryRoundTrip(t *testing.T) {
	cases := []Info{
		{State: StateFresh},
		{State: StateUnclaimed, Manager: astral.GenerateIdentity()},
		{State: StateClaimed, NodeAlias: "node", UserAlias: "user"},
	}

	for _, orig := range cases {
		data, err := astral.EncodeBytes(&orig)
		if err != nil {
			t.Fatalf("encode: %v", err)
		}

		got, err := astral.DecodeAs[*Info](data)
		if err != nil {
			t.Fatalf("decode: %v", err)
		}

		if got.State != orig.State || !got.Manager.IsEqual(orig.Manager) ||
			got.NodeAlias != orig.NodeAlias || got.UserAlias != orig.UserAlias {
			t.Fatalf("round trip = %+v; want %+v", got, orig)
		}
	}
}

func TestInfo_JSONNamesStateAndManager(t *testing.T) {
	manager := astral.GenerateIdentity()
	data, err := json.Marshal(astral.Objectify(&Info{State: StateUnclaimed, Manager: manager}))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var fields map[string]any
	if err = json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if fields["State"] != StateUnclaimed || fields["Manager"] != manager.String() {
		t.Fatalf("json = %s; want State %q and Manager %v", data, StateUnclaimed, manager)
	}
}

// infoBeforeUser is the layout of Info before it carried User.
type infoBeforeUser struct {
	NodeAlias  astral.String8
	UserAlias  astral.String8
	ContractID *astral.ObjectID
	Contract   *auth.SignedContract
	State      astral.String8
	Manager    *astral.Identity
}

func (infoBeforeUser) ObjectType() string { return "mod.user.info" }

func TestInfo_UserRoundTrip(t *testing.T) {
	sent := &Info{State: StateClaimed, NodeAlias: "node", UserAlias: "user", User: astral.GenerateIdentity()}

	data, err := astral.EncodeBytes(sent)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	got, err := astral.DecodeAs[*Info](data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !got.User.IsEqual(sent.User) {
		t.Fatalf("User = %v; want %v", got.User, sent.User)
	}

	j, err := json.Marshal(astral.Objectify(sent))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]any
	if err = json.Unmarshal(j, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if fields["User"] != sent.User.String() {
		t.Fatalf("json = %s; want User %v", j, sent.User)
	}
}

// User is appended last. A decoder that predates it reads the older fields of
// a newer payload and leaves the rest of the frame unread, and JSON without
// User decodes with a nil User. An older binary payload does not decode with
// this Info (see the why: on Info.User).
func TestInfo_UserIsAppended(t *testing.T) {
	manager := astral.GenerateIdentity()

	var buf bytes.Buffer
	sent := Info{State: StateClaimed, NodeAlias: "node", Manager: manager, User: astral.GenerateIdentity()}
	if _, err := sent.WriteTo(&buf); err != nil {
		t.Fatalf("write: %v", err)
	}
	var older infoBeforeUser
	if _, err := astral.Objectify(&older).ReadFrom(&buf); err != nil {
		t.Fatalf("old decoder: %v", err)
	}
	if older.State != sent.State || older.NodeAlias != sent.NodeAlias || !older.Manager.IsEqual(manager) {
		t.Fatalf("old decoder read %+v", older)
	}

	old, err := json.Marshal(astral.Objectify(&infoBeforeUser{State: StateClaimed, NodeAlias: "node", Manager: manager}))
	if err != nil {
		t.Fatalf("marshal old: %v", err)
	}
	var got Info
	if err = astral.Objectify(&got).UnmarshalJSON(old); err != nil {
		t.Fatalf("unmarshal old: %v", err)
	}
	if got.User != nil || got.State != StateClaimed || got.NodeAlias != "node" || !got.Manager.IsEqual(manager) {
		t.Fatalf("old json %s decoded as %+v", old, got)
	}
}
