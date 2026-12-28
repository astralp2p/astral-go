package sys

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/services"
	"github.com/astralp2p/astral-go/astral"
)

// TestRegisterManagerRequestRoundTrip requires a request to survive a binary
// and a JSON round trip unchanged.
func TestRegisterManagerRequestRoundTrip(t *testing.T) {
	obj := &RegisterManagerRequest{
		Name:            "control-plane",
		ContractPermits: []*auth.Clause{{Type: "mod.user.see_swarm_action"}},
		Policies: []*PolicyBinding{
			{Policy: "example_policy", Operation: "cp.example_op"},
			{Policy: "other_policy", Operation: "cp.other_op", Timeout: astral.Duration(time.Minute)},
		},
	}

	var first bytes.Buffer
	if _, err := obj.WriteTo(&first); err != nil {
		t.Fatalf("write: %v", err)
	}
	want := append([]byte(nil), first.Bytes()...)
	var fresh RegisterManagerRequest
	if _, err := fresh.ReadFrom(&first); err != nil {
		t.Fatalf("read: %v", err)
	}
	var second bytes.Buffer
	if _, err := fresh.WriteTo(&second); err != nil {
		t.Fatalf("rewrite: %v", err)
	}
	if !bytes.Equal(want, second.Bytes()) {
		t.Fatal("binary round trip changed the request")
	}

	j, err := obj.MarshalJSON()
	if err != nil {
		t.Fatalf("marshal json: %v", err)
	}
	var fromJSON RegisterManagerRequest
	if err := fromJSON.UnmarshalJSON(j); err != nil {
		t.Fatalf("unmarshal json: %v (%s)", err, j)
	}
	j2, err := fromJSON.MarshalJSON()
	if err != nil {
		t.Fatalf("remarshal json: %v", err)
	}
	if !bytes.Equal(j, j2) {
		t.Fatalf("json round trip changed the request: %s != %s", j, j2)
	}
}

// TestRegisterManagerRequestHasNoGrantPermits: grants no longer exist, so the
// manager asks for its permits in ContractPermits alone, and a JSON request
// names no GrantPermits.
func TestRegisterManagerRequestHasNoGrantPermits(t *testing.T) {
	want := []string{"Name", "ContractPermits", "Policies"}
	typ := reflect.TypeOf(RegisterManagerRequest{})
	var got []string
	for i := range typ.NumField() {
		got = append(got, typ.Field(i).Name)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("fields: got %v, want %v", got, want)
	}

	j, err := RegisterManagerRequest{Name: "control-plane"}.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(j, []byte("GrantPermits")) {
		t.Fatalf("JSON names GrantPermits: %s", j)
	}
}

// TestGoldenRegisterManagerRequestWithoutGrantPermits pins the payload and the
// object ID of a manager request without GrantPermits: Name as a string8, then
// ContractPermits and Policies, each a uint32 count and each element behind a
// presence byte. The interim line at 8bfa2352 writes the same bytes, and
// astral-py's MANAGER_GO_VECTORS holds them for the same two requests.
func TestGoldenRegisterManagerRequestWithoutGrantPermits(t *testing.T) {
	scope := astral.NewBundle()
	if err := scope.Append(&services.DiscoveryScope{Rules: []*services.DiscoveryRule{{Services: []astral.String8{"inference"}}}}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		req     *RegisterManagerRequest
		payload string
		id      string
	}{
		{
			name:    "empty",
			req:     &RegisterManagerRequest{},
			payload: "00" + "00000000" + "00000000",
			id:      "data1nh81ggwiq19eb39yyu78s8i7apfk6nywhrtgq637aza8o5pb6n7ph",
		},
		{
			name: "a constrained and a delegable permit, two bindings",
			req: &RegisterManagerRequest{
				Name: "manager",
				ContractPermits: []*auth.Clause{
					{Type: "mod.services.service_discovery_action", Constraints: scope},
					{Type: "mod.auth.see_objects_action", Delegation: 1},
				},
				Policies: []*PolicyBinding{
					{Policy: "example_policy", Operation: "cp.example_op", Timeout: astral.Duration(30 * time.Second)},
					{Policy: "other_policy", Operation: "cp.other_op"},
				},
			},
			payload: "07" + "6d616e61676572" +
				"00000002" +
				"01" + "25" + "6d6f642e73657276696365732e736572766963655f646973636f766572795f616374696f6e" +
				"01" + "00000001" + "00000035" + "1c" + "6d6f642e73657276696365732e646973636f766572795f73636f7065" +
				"00000001" + "01" + "00000001" + "01" + "09" + "696e666572656e6365" + "00000000" + "00" +
				"01" + "1b" + "6d6f642e617574682e7365655f6f626a656374735f616374696f6e" + "00" + "01" +
				"00000002" +
				"01" + "0e" + "6578616d706c655f706f6c696379" + "0d" + "63702e6578616d706c655f6f70" + "00000006fc23ac00" +
				"01" + "0c" + "6f746865725f706f6c696379" + "0b" + "63702e6f746865725f6f70" + "0000000000000000",
			id: "data1org5jo4tponuwidc9wr4yj498i7dpdk371nsd3fb64idibrger1gi",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if _, err := tc.req.WriteTo(&buf); err != nil {
				t.Fatalf("write: %v", err)
			}
			if got := hex.EncodeToString(buf.Bytes()); got != tc.payload {
				t.Fatalf("payload:\n got %v\nwant %v", got, tc.payload)
			}
			id, err := astral.ResolveObjectID(tc.req)
			if err != nil {
				t.Fatalf("ID: %v", err)
			}
			if id.String() != tc.id {
				t.Errorf("ID = %v; want %v", id, tc.id)
			}

			var got RegisterManagerRequest
			if _, err := got.ReadFrom(bytes.NewReader(buf.Bytes())); err != nil {
				t.Fatalf("read: %v", err)
			}
			again, err := astral.ResolveObjectID(&got)
			if err != nil || again.String() != tc.id {
				t.Errorf("the decoded request resolves to %v, %v; want %v", again, err, tc.id)
			}
		})
	}
}

func TestSysObjectTypes(t *testing.T) {
	for want, obj := range map[string]astral.Object{
		"mod.sys.register_manager_request": &RegisterManagerRequest{},
		"mod.sys.policy_binding":           &PolicyBinding{},
		"mod.sys.device_class":             &DeviceClass{},
		"mod.sys.device_os":                &DeviceOS{},
		"mod.sys.device_arch":              &DeviceArch{},
		"mod.sys.os_version":               &OSVersion{},
		"mod.sys.hardware":                 &Hardware{},
		"mod.sys.power_source":             &PowerSource{},
		"mod.sys.battery":                  &Battery{},
		"mod.sys.astrald_version":          &AstraldVersion{},
	} {
		if got := obj.ObjectType(); got != want {
			t.Errorf("%T.ObjectType() = %q, want %q", obj, got, want)
		}
		if _, ok := astral.New(want).(astral.Object); !ok {
			t.Errorf("%q is not registered", want)
		}
	}
}
