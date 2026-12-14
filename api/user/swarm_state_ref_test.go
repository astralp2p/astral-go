package user

import (
	"errors"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

func TestSwarmStateRef_NamePathParse(t *testing.T) {
	id, err := astral.ResolveObjectID(astral.NewString8("entry"))
	if err != nil {
		t.Fatal(err)
	}
	ref := &SwarmStateRef{Kind: "mod.auth.signed_contract", ID: id}

	if want := "mod.auth.signed_contract/" + id.String(); ref.Name() != want {
		t.Fatalf("Name = %q; want %q", ref.Name(), want)
	}
	if want := "/swarmstate/mod.auth.signed_contract/" + id.String(); ref.Path() != want {
		t.Fatalf("Path = %q; want %q", ref.Path(), want)
	}

	got, err := ParseSwarmStateRef(ref.Name())
	if err != nil {
		t.Fatalf("parse %q: %v", ref.Name(), err)
	}
	if got.Kind != ref.Kind || !got.ID.IsEqual(id) || got.Name() != ref.Name() {
		t.Fatalf("parsed %+v; want %+v", got, ref)
	}
}

// The parser cuts at the last '/', so a kind that holds one keeps it.
func TestParseSwarmStateRef_CutsAtTheLastSlash(t *testing.T) {
	id, _ := astral.ResolveObjectID(astral.NewString8("entry"))

	got, err := ParseSwarmStateRef("a/b/" + id.String())
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != "a/b" || !got.ID.IsEqual(id) {
		t.Fatalf("parsed %+v; want kind a/b and %v", got, id)
	}
}

func TestParseSwarmStateRef_Refuses(t *testing.T) {
	id, _ := astral.ResolveObjectID(astral.NewString8("entry"))

	for _, name := range []string{
		"",
		"x",
		"/" + id.String(),
		"kind/",
		"kind/not-an-id",
		id.String(),
		// a partial ID names no entry file
		"kind/" + id.PartialString(),
	} {
		if ref, err := ParseSwarmStateRef(name); err == nil {
			t.Errorf("%q parsed as %+v; want an error", name, ref)
		}
	}

	_, err := ParseSwarmStateRef("kind/" + id.PartialString())
	if !errors.Is(err, astral.ErrPartialObjectID) {
		t.Fatalf("partial ID: err = %v; want %v", err, astral.ErrPartialObjectID)
	}
}
