package auth

import (
	"bytes"
	"testing"
)

func TestClauseRoundTrip(t *testing.T) {
	p := &Clause{Type: "test.action", Delegation: 3}

	var buf bytes.Buffer
	_, err := p.WriteTo(&buf)
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	var bin Clause
	_, err = bin.ReadFrom(&buf)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if bin.Type != p.Type || bin.Delegation != p.Delegation {
		t.Fatalf("binary round-trip: got %+v, want %+v", bin, *p)
	}

	j, err := p.MarshalJSON()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var js Clause
	err = js.UnmarshalJSON(j)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if js.Type != p.Type || js.Delegation != p.Delegation {
		t.Fatalf("json round-trip: got %+v, want %+v", js, *p)
	}
}
