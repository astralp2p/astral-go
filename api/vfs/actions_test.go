package vfs

import (
	"bytes"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

func bundleOf(t *testing.T, objects ...astral.Object) *astral.Bundle {
	t.Helper()
	b := astral.NewBundle()
	if err := b.Append(objects...); err != nil {
		t.Fatalf("append: %v", err)
	}
	return b
}

// TestScopedActionConstraints covers the read and write actions: both follow
// the same rules. The action names the VFS "docs" of vfsID.
func TestScopedActionConstraints(t *testing.T) {
	vfsID := astral.GenerateIdentity()
	other := astral.GenerateIdentity()
	ref := func(id *astral.Identity, name string) *Ref { return &Ref{VFS: id, Name: astral.String8(name)} }

	for _, kind := range []struct {
		name string
		make func(*astral.Identity) auth.Authorizable
	}{
		{"read", func(id *astral.Identity) auth.Authorizable { return &ReadAction{VFSID: id, Name: "docs"} }},
		{"write", func(id *astral.Identity) auth.Authorizable { return &WriteAction{VFSID: id, Name: "docs"} }},
	} {
		action := kind.make(vfsID)
		c := action.(auth.Constrainable)

		for _, tc := range []struct {
			name string
			cs   *astral.Bundle
			want bool
		}{
			{"nil", nil, false},
			{"empty", astral.NewBundle(), false},
			{"listed", bundleOf(t, vfsID), true},
			{"listed among others", bundleOf(t, other, vfsID), true},
			{"not listed", bundleOf(t, other), false},
			{"zero identity member", bundleOf(t, &astral.Identity{}), false},
			{"zero identity member beside listed", bundleOf(t, vfsID, &astral.Identity{}), false},
			{"non-identity member", bundleOf(t, astral.NewError("x")), false},
			{"non-identity member beside listed", bundleOf(t, vfsID, astral.NewError("x")), false},

			{"ref to the VFS", bundleOf(t, ref(vfsID, "docs")), true},
			{"ref to another name of the identity", bundleOf(t, ref(vfsID, DefaultName)), false},
			{"ref to the name of another identity", bundleOf(t, ref(other, "docs")), false},
			{"ref among other refs", bundleOf(t, ref(other, "docs"), ref(vfsID, "x"), ref(vfsID, "docs")), true},
			{"ref with a zero identity", bundleOf(t, ref(&astral.Identity{}, "docs")), false},
			{"ref with a nil identity", bundleOf(t, ref(nil, "docs")), false},
			{"ref with an empty name", bundleOf(t, ref(vfsID, "")), false},
			{"ref with an invalid name", bundleOf(t, ref(vfsID, "a/b")), false},

			{"mixed: identity listed, ref to another name", bundleOf(t, ref(vfsID, "x"), vfsID), true},
			{"mixed: other identity, ref to the VFS", bundleOf(t, other, ref(vfsID, "docs")), true},
			{"mixed: other identity, ref to another name", bundleOf(t, other, ref(vfsID, "x")), false},
			{"mixed: invalid ref beside listed identity", bundleOf(t, vfsID, ref(vfsID, "")), false},
			{"mixed: zero identity beside ref to the VFS", bundleOf(t, ref(vfsID, "docs"), &astral.Identity{}), false},
			{"mixed: non-identity beside ref to the VFS", bundleOf(t, ref(vfsID, "docs"), astral.NewError("x")), false},
		} {
			t.Run(kind.name+"/"+tc.name, func(t *testing.T) {
				if got := c.ApplyConstraints(tc.cs); got != tc.want {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			})
		}

		t.Run(kind.name+"/zero VFSID matches nothing", func(t *testing.T) {
			zero := kind.make(&astral.Identity{}).(auth.Constrainable)
			if zero.ApplyConstraints(bundleOf(t, vfsID)) || zero.ApplyConstraints(bundleOf(t, &astral.Identity{})) {
				t.Fatal("zero VFSID matched a bundle")
			}
			nilID := kind.make(nil).(auth.Constrainable)
			if nilID.ApplyConstraints(bundleOf(t, vfsID)) {
				t.Fatal("nil VFSID matched a bundle")
			}
		})
	}
}

// TestClauseWithoutConstraintsIsRefused: a read or write clause names the VFSes it covers; a manage clause takes none.
func TestClauseWithoutConstraintsIsRefused(t *testing.T) {
	for _, action := range []astral.Object{&ReadAction{}, &WriteAction{}} {
		if auth.ValidateClause(&auth.Clause{Type: astral.String8(action.ObjectType())}, false) == nil {
			t.Fatalf("%s: unconstrained clause accepted", action.ObjectType())
		}
		if err := auth.ValidateClause(&auth.Clause{Type: astral.String8(action.ObjectType()), Constraints: bundleOf(t, astral.GenerateIdentity())}, false); err != nil {
			t.Fatalf("%s: constrained clause refused: %v", action.ObjectType(), err)
		}
	}

	manage := astral.String8(ManageAction{}.ObjectType())
	if err := auth.ValidateClause(&auth.Clause{Type: manage}, false); err != nil {
		t.Fatalf("manage: clause refused: %v", err)
	}
	if auth.ValidateClause(&auth.Clause{Type: manage, Constraints: bundleOf(t, astral.GenerateIdentity())}, false) == nil {
		t.Fatal("manage: constrained clause accepted")
	}
}

func TestClauseConstraintsMustListNonZeroIdentities(t *testing.T) {
	id := astral.GenerateIdentity()

	for _, tc := range []struct {
		name string
		cs   *astral.Bundle
		ok   bool
	}{
		{"one identity", bundleOf(t, id), true},
		{"two identities", bundleOf(t, id, astral.GenerateIdentity()), true},
		{"nil", nil, false},
		{"empty", astral.NewBundle(), false},
		{"zero identity", bundleOf(t, &astral.Identity{}), false},
		{"zero identity beside listed", bundleOf(t, id, &astral.Identity{}), false},
		{"non-identity", bundleOf(t, astral.NewError("x")), false},
		{"non-identity beside listed", bundleOf(t, id, astral.NewError("x")), false},
		{"one ref", bundleOf(t, &Ref{VFS: id, Name: "docs"}), true},
		{"identity and ref", bundleOf(t, id, &Ref{VFS: astral.GenerateIdentity(), Name: DefaultName}), true},
		{"ref with a zero identity", bundleOf(t, &Ref{VFS: &astral.Identity{}, Name: "docs"}), false},
		{"ref with an empty name", bundleOf(t, &Ref{VFS: id}), false},
		{"ref with an invalid name", bundleOf(t, &Ref{VFS: id, Name: ".."}), false},
		{"invalid ref beside listed", bundleOf(t, id, &Ref{VFS: id}), false},
	} {
		for _, action := range []astral.Object{&ReadAction{}, &WriteAction{}} {
			t.Run(action.ObjectType()+"/"+tc.name, func(t *testing.T) {
				v := action.(auth.ConstraintValidator)
				if err := v.ValidateConstraints(tc.cs); (err == nil) != tc.ok {
					t.Fatalf("ValidateConstraints: got %v, want ok=%v", err, tc.ok)
				}
				clause := &auth.Clause{Type: astral.String8(action.ObjectType()), Constraints: tc.cs}
				if err := auth.ValidateClause(clause, false); (err == nil) != tc.ok {
					t.Fatalf("ValidateClause: got %v, want ok=%v", err, tc.ok)
				}
			})
		}
	}
}

func TestClauseAllowsListedVFS(t *testing.T) {
	vfsID := astral.GenerateIdentity()
	action := &ReadAction{VFSID: vfsID, Name: DefaultName}
	clause := &auth.Clause{Type: astral.String8(action.ObjectType()), Constraints: bundleOf(t, vfsID)}

	if !clause.Allows(action) {
		t.Fatal("permit listing the VFS refused")
	}
	if !clause.Allows(&ReadAction{VFSID: vfsID, Name: "docs"}) {
		t.Fatal("permit listing the identity refused another name of it")
	}
	if clause.Allows(&ReadAction{VFSID: astral.GenerateIdentity(), Name: DefaultName}) {
		t.Fatal("permit allowed an unlisted VFS")
	}
	if clause.Allows(&WriteAction{VFSID: vfsID, Name: DefaultName}) {
		t.Fatal("read permit allowed write")
	}
}

// TestClauseAllowsReferencedVFSOnly: a clause listing a mod.vfs.ref covers that
// one name and never another name of the same identity.
func TestClauseAllowsReferencedVFSOnly(t *testing.T) {
	vfsID := astral.GenerateIdentity()
	write := astral.String8(WriteAction{}.ObjectType())
	clause := &auth.Clause{Type: write, Constraints: bundleOf(t, &Ref{VFS: vfsID, Name: "docs"})}

	if err := auth.ValidateClause(clause, false); err != nil {
		t.Fatalf("clause refused: %v", err)
	}
	if !clause.Allows(&WriteAction{VFSID: vfsID, Name: "docs", Path: "/a"}) {
		t.Fatal("permit referencing the VFS refused")
	}
	for _, name := range []astral.String8{DefaultName, "docs2", ""} {
		if clause.Allows(&WriteAction{VFSID: vfsID, Name: name}) {
			t.Fatalf("permit referencing docs allowed %q", name)
		}
	}
	if clause.Allows(&WriteAction{VFSID: astral.GenerateIdentity(), Name: "docs"}) {
		t.Fatal("permit allowed the name of another identity")
	}
}

func TestActionsRoundTrip(t *testing.T) {
	vfsID := astral.GenerateIdentity()
	actor := astral.GenerateIdentity()

	var buf bytes.Buffer
	in := &ReadAction{Check: auth.NewCheck(actor), VFSID: vfsID, Name: DefaultName, Path: "/swarmstate/k/id"}
	if _, err := in.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	var out ReadAction
	if _, err := out.ReadFrom(&buf); err != nil {
		t.Fatal(err)
	}
	if !out.VFSID.IsEqual(vfsID) || !out.ActorID.IsEqual(actor) || out.Nonce != in.Nonce ||
		out.Name != in.Name || out.Path != in.Path {
		t.Fatalf("round trip changed the action: %+v", out)
	}

	buf.Reset()
	inW := &WriteAction{Check: auth.NewCheck(actor), VFSID: vfsID, Name: "docs", Path: "/a/b"}
	if _, err := inW.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	var outW WriteAction
	if _, err := outW.ReadFrom(&buf); err != nil {
		t.Fatal(err)
	}
	if !outW.VFSID.IsEqual(vfsID) || outW.Name != inW.Name || outW.Path != inW.Path {
		t.Fatalf("round trip changed the action: %+v", outW)
	}

	buf.Reset()
	inM := &ManageAction{Check: auth.NewCheck(actor), VFSID: vfsID, Name: "docs"}
	if _, err := inM.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	var outM ManageAction
	if _, err := outM.ReadFrom(&buf); err != nil {
		t.Fatal(err)
	}
	if !outM.VFSID.IsEqual(vfsID) || outM.Name != inM.Name {
		t.Fatalf("round trip changed the action: %+v", outM)
	}
}

// TestActionsWireOrder: the name follows the VFS identity and precedes the
// path, so an action with a longer name moves the path by the extra bytes.
func TestActionsWireOrder(t *testing.T) {
	vfsID := astral.GenerateIdentity()
	check := auth.NewCheck(astral.GenerateIdentity())

	encode := func(a astral.Object) []byte {
		var buf bytes.Buffer
		if _, err := a.WriteTo(&buf); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	short := encode(&ReadAction{Check: check, VFSID: vfsID, Name: "a", Path: "/p"})
	long := encode(&ReadAction{Check: check, VFSID: vfsID, Name: "abc", Path: "/p"})
	if len(long)-len(short) != 2 || !bytes.HasSuffix(short, []byte{1, 'a', 0, 2, '/', 'p'}) {
		t.Fatalf("name is not a string8 before the path: %x", short)
	}
}

func TestErrorsText(t *testing.T) {
	want := map[string]error{
		"not permitted":    ErrNotPermitted,
		"no such vfs":      ErrNoSuchVFS,
		"invalid path":     ErrInvalidPath,
		"not found":        ErrNotFound,
		"not a folder":     ErrNotAFolder,
		"is a folder":      ErrIsAFolder,
		"already exists":   ErrAlreadyExists,
		"folder not empty": ErrFolderNotEmpty,
		"quota exceeded":   ErrQuotaExceeded,
		"no inodes left":   ErrNoInodesLeft,
		"invalid time":     ErrInvalidTime,
		"no storage":       ErrNoStorage,
		"invalid endpoint": ErrInvalidEndpoint,
		"invalid name":     ErrInvalidName,
		"no vfses left":    ErrNoVFSesLeft,
	}
	if len(want) != 15 {
		t.Fatalf("%d error values, want 15", len(want))
	}
	for text, err := range want {
		if err.Error() != text {
			t.Errorf("got %q, want %q", err.Error(), text)
		}
	}
}
