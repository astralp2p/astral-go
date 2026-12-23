package vfs

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

func TestWatchTypesRoundTrip(t *testing.T) {
	for _, tc := range []struct{ in, bin, js astral.Object }{
		{&WatchEvent{WD: -1, Mask: InMovedTo | InIsDir, Cookie: 7, Name: "sub", ID: fileID("x")}, &WatchEvent{}, &WatchEvent{}},
		{&WatchEvent{WD: 1, Mask: InIgnored}, &WatchEvent{}, &WatchEvent{}},
		{&AddWatch{Path: "/conf", Mask: InAllEvents | InOneshot}, &AddWatch{}, &AddWatch{}},
		{&WatchDescriptor{WD: 3}, &WatchDescriptor{}, &WatchDescriptor{}},
		{&RmWatch{WD: 3}, &RmWatch{}, &RmWatch{}},
	} {
		var want, got bytes.Buffer
		if _, err := tc.in.WriteTo(&want); err != nil {
			t.Fatal(err)
		}
		if _, err := tc.bin.ReadFrom(bytes.NewReader(want.Bytes())); err != nil {
			t.Fatal(err)
		}
		if _, err := tc.bin.WriteTo(&got); err != nil || !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Errorf("%s: binary round trip = %+v, %v; want %+v", tc.in.ObjectType(), tc.bin, err, tc.in)
		}

		j, err := json.Marshal(tc.in)
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(j, tc.js); err != nil {
			t.Fatal(err)
		}
		got.Reset()
		if _, err := tc.js.WriteTo(&got); err != nil || !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Errorf("%s: json round trip of %s = %+v, %v; want %+v", tc.in.ObjectType(), j, tc.js, err, tc.in)
		}
	}
}
