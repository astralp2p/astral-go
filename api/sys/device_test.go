package sys

import (
	"bytes"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

// deviceFacts holds one populated value of each attachment of the sys offering,
// in the offering's order.
func deviceFacts() []astral.Object {
	return []astral.Object{
		&DeviceClass{Class: ClassDesktop},
		&DeviceOS{OS: "linux"},
		&DeviceArch{Arch: "amd64"},
		&OSVersion{Version: "Ubuntu 24.04.1 LTS"},
		&Hardware{CPUCores: 8, MemoryTotal: 16777216000},
		&PowerSource{Source: SourceExternal},
		&Battery{Level: 80, State: BatteryCharging},
		&AstraldVersion{Version: "v0-alpha1-1749-g18bdb38e"},
	}
}

// TestDeviceFactsRoundTrip requires each attachment to survive a binary and a
// JSON round trip unchanged.
func TestDeviceFactsRoundTrip(t *testing.T) {
	type jsonObject interface {
		astral.Object
		MarshalJSON() ([]byte, error)
		UnmarshalJSON([]byte) error
	}

	for _, obj := range deviceFacts() {
		t.Run(obj.ObjectType(), func(t *testing.T) {
			var want bytes.Buffer
			if _, err := obj.WriteTo(&want); err != nil {
				t.Fatalf("write: %v", err)
			}
			fresh := astral.New(obj.ObjectType())
			if _, err := fresh.ReadFrom(bytes.NewReader(want.Bytes())); err != nil {
				t.Fatalf("read: %v", err)
			}
			var got bytes.Buffer
			if _, err := fresh.WriteTo(&got); err != nil {
				t.Fatalf("rewrite: %v", err)
			}
			if !bytes.Equal(want.Bytes(), got.Bytes()) {
				t.Fatalf("binary round trip changed the object: %x != %x", want.Bytes(), got.Bytes())
			}

			j, err := obj.(jsonObject).MarshalJSON()
			if err != nil {
				t.Fatalf("marshal json: %v", err)
			}
			fromJSON := astral.New(obj.ObjectType()).(jsonObject)
			if err := fromJSON.UnmarshalJSON(j); err != nil {
				t.Fatalf("unmarshal json: %v (%s)", err, j)
			}
			j2, err := fromJSON.MarshalJSON()
			if err != nil {
				t.Fatalf("remarshal json: %v", err)
			}
			if !bytes.Equal(j, j2) {
				t.Fatalf("json round trip changed the object: %s != %s", j, j2)
			}
		})
	}
}

// TestDeviceFactsDecodeFromABundle requires a Bundle of every attachment to
// decode with each attachment in its place.
func TestDeviceFactsDecodeFromABundle(t *testing.T) {
	want := deviceFacts()
	bundle := astral.NewBundle()
	for _, obj := range want {
		if err := bundle.Append(obj); err != nil {
			t.Fatalf("append %v: %v", obj.ObjectType(), err)
		}
	}

	var buf bytes.Buffer
	if _, err := bundle.WriteTo(&buf); err != nil {
		t.Fatalf("write: %v", err)
	}
	fresh := astral.NewBundle()
	if _, err := fresh.ReadFrom(&buf); err != nil {
		t.Fatalf("read: %v", err)
	}

	got := fresh.Objects()
	if len(got) != len(want) {
		t.Fatalf("decoded %v attachments, want %v", len(got), len(want))
	}
	for i := range want {
		wantID, err := astral.ResolveObjectID(want[i])
		if err != nil {
			t.Fatal(err)
		}
		gotID, err := astral.ResolveObjectID(got[i])
		if err != nil {
			t.Fatal(err)
		}
		if gotID.String() != wantID.String() {
			t.Errorf("attachment %v is %v, want %v", i, got[i].ObjectType(), want[i].ObjectType())
		}
	}
}
