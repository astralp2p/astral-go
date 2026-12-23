package apphost

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"slices"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

// TestRegisterRequestHasNoPermitFields: registration asks for no permits
// (decided 2026-12-08), so the request holds the app's name, its VFS
// switches and its attachments alone, and a JSON request names no permit list.
func TestRegisterRequestHasNoPermitFields(t *testing.T) {
	want := []string{"Name", "Vfs", "Evaluator", "Attachments"}
	typ := reflect.TypeOf(RegisterRequest{})
	var got []string
	for i := range typ.NumField() {
		got = append(got, typ.Field(i).Name)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("fields: got %v, want %v", got, want)
	}

	j, err := RegisterRequest{Name: "notes"}.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(j, []byte("Permits")) {
		t.Fatalf("JSON names a permit list: %s", j)
	}
}

// TestRegisterRequestJSONWithPermitListsIsRefused: a client written before the
// permit lists left learns that they left, as JSON decoding refuses a field
// the type lacks, instead of losing the permits it asked for unseen.
func TestRegisterRequestJSONWithPermitListsIsRefused(t *testing.T) {
	for _, j := range []string{
		`{"Name":"app","GrantPermits":[]}`,
		`{"Name":"app","ContractPermits":[]}`,
	} {
		var req RegisterRequest
		if err := req.UnmarshalJSON([]byte(j)); err == nil {
			t.Errorf("%s decoded as %+v", j, req)
		}
	}
}

// TestGoldenRegisterRequestWithoutPermitFields pins the payload of a register
// request, the bytes WriteTo writes: Name as a string8, then Vfs and Evaluator,
// each a presence byte (00 for nil) and, when present, the bool byte, then
// Attachments as a bytes16.
func TestGoldenRegisterRequestWithoutPermitFields(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  *RegisterRequest
		hex  string
	}{
		{
			name: "empty",
			req:  &RegisterRequest{},
			hex:  "00" + "00" + "00" + "0000",
		},
		{
			name: "named, with a VFS the app does not evaluate",
			req:  &RegisterRequest{Name: "notes", Vfs: astral.NewBool(true), Evaluator: astral.NewBool(false)},
			hex:  "05" + "6e6f746573" + "0101" + "0100" + "0000",
		},
		{
			name: "with attachments",
			req:  &RegisterRequest{Name: "notes", Attachments: astral.Bytes16{0xca, 0xfe}},
			hex:  "05" + "6e6f746573" + "00" + "00" + "0002" + "cafe",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if _, err := tc.req.WriteTo(&buf); err != nil {
				t.Fatalf("write: %v", err)
			}
			if got := hex.EncodeToString(buf.Bytes()); got != tc.hex {
				t.Fatalf("payload: got %s, want %s", got, tc.hex)
			}

			b, _ := hex.DecodeString(tc.hex)
			var got RegisterRequest
			if _, err := got.ReadFrom(bytes.NewReader(b)); err != nil {
				t.Fatalf("read: %v", err)
			}
			if !reflect.DeepEqual(&got, tc.req) {
				t.Fatalf("decoded %+v, want %+v", got, tc.req)
			}
		})
	}
}
