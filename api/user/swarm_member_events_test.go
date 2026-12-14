package user

import (
	"encoding/json"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

// swarmMemberEvents returns one populated value of every member event type.
func swarmMemberEvents() []astral.Object {
	node := astral.GenerateIdentity()
	return []astral.Object{
		&SwarmMemberJoined{NodeID: node},
		&SwarmMemberLeft{NodeID: node},
		&SwarmMemberPowerChanged{NodeID: node},
		&SwarmNodeBanned{NodeID: node},
	}
}

func TestSwarmMemberEvents_BinaryRoundTrip(t *testing.T) {
	for _, orig := range swarmMemberEvents() {
		data, err := astral.EncodeBytes(orig)
		if err != nil {
			t.Fatalf("%s encode: %v", orig.ObjectType(), err)
		}
		got, err := astral.DecodeAs[astral.Object](data)
		if err != nil {
			t.Fatalf("%s decode: %v", orig.ObjectType(), err)
		}
		sameObject(t, orig, got)
	}
}

func TestSwarmMemberEvents_JSONRoundTrip(t *testing.T) {
	for _, orig := range swarmMemberEvents() {
		data, err := json.Marshal(orig)
		if err != nil {
			t.Fatalf("%s marshal: %v", orig.ObjectType(), err)
		}
		got := astral.New(orig.ObjectType())
		if got == nil {
			t.Fatalf("%s not registered", orig.ObjectType())
		}
		if err := json.Unmarshal(data, got); err != nil {
			t.Fatalf("%s unmarshal: %v", orig.ObjectType(), err)
		}
		sameObject(t, orig, got)
	}
}
