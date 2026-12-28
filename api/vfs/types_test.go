package vfs

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

func TestEntryRoundTrip(t *testing.T) {
	in := Entry{Name: "sub", ID: fileID("x"), Flags: FlagFolder, ModTime: vectorTime, CreationTime: vectorCreationTime}

	var buf bytes.Buffer
	if _, err := in.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	var out Entry
	if _, err := out.ReadFrom(&buf); err != nil {
		t.Fatal(err)
	}
	if out.Name != in.Name || !out.ID.IsEqual(&in.ID) || out.Flags != in.Flags ||
		!out.ModTime.Time().Equal(in.ModTime.Time()) ||
		!out.CreationTime.Time().Equal(in.CreationTime.Time()) || !out.IsFolder() {
		t.Fatalf("round trip changed the entry: %+v", out)
	}

	if _, err := json.Marshal(in); err != nil {
		t.Fatal(err)
	}
}

func TestInfoRoundTrip(t *testing.T) {
	in := Info{
		VFS: astral.GenerateIdentity(), Name: "docs", Root: fileID("r"), Usage: 1, Quota: 2, Inodes: 3, InodeLimit: 4,
		Evaluator: "astral://app:vfs.authorize",
		VFSUsage:  5, VFSInodes: 6, VFSCount: 7, VFSLimit: 8,
	}

	var buf bytes.Buffer
	if _, err := in.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	var out Info
	if _, err := out.ReadFrom(&buf); err != nil {
		t.Fatal(err)
	}
	if !out.VFS.IsEqual(in.VFS) || out.Name != in.Name || !out.Root.IsEqual(&in.Root) ||
		out.Usage != 1 || out.Quota != 2 || out.Inodes != 3 || out.InodeLimit != 4 ||
		out.Evaluator != in.Evaluator || out.VFSUsage != 5 || out.VFSInodes != 6 ||
		out.VFSCount != 7 || out.VFSLimit != 8 {
		t.Fatalf("round trip changed the info: %+v", out)
	}

	// note: the wire order is VFS, Name, Root, Usage, Quota, Inodes,
	// InodeLimit, Evaluator, VFSUsage, VFSInodes, VFSCount, VFSLimit. The
	// encoding is built here field by field, so a reordered struct fails.
	var want bytes.Buffer
	want.WriteByte(1) // note: a non-nil pointer field is encoded after a presence byte.
	for _, o := range []astral.Object{
		in.VFS, &in.Name, &in.Root, &in.Usage, &in.Quota, &in.Inodes, &in.InodeLimit, &in.Evaluator,
		&in.VFSUsage, &in.VFSInodes, &in.VFSCount, &in.VFSLimit,
	} {
		if _, err := o.WriteTo(&want); err != nil {
			t.Fatal(err)
		}
	}
	buf.Reset()
	if _, err := in.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), want.Bytes()) {
		t.Fatalf("wire order differs:\n got %x\nwant %x", buf.Bytes(), want.Bytes())
	}
	tail := []byte{0, 0, 0, 0, 0, 0, 0, 5, 0, 0, 0, 0, 0, 0, 0, 6, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 8}
	if !bytes.HasSuffix(buf.Bytes(), append([]byte(in.Evaluator), tail...)) {
		t.Fatalf("the VFS fields do not follow the evaluator: %x", buf.Bytes())
	}

	j, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var fromJSON Info
	if err := json.Unmarshal(j, &fromJSON); err != nil {
		t.Fatal(err)
	}
	if fromJSON.Evaluator != in.Evaluator || fromJSON.Name != in.Name || fromJSON.VFSCount != 7 || fromJSON.VFSLimit != 8 {
		t.Fatalf("json round trip changed the info: %+v", fromJSON)
	}
}

func TestRefRoundTrip(t *testing.T) {
	in := Ref{VFS: astral.GenerateIdentity(), Name: "docs"}

	var buf bytes.Buffer
	if _, err := in.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(buf.Bytes(), []byte{4, 'd', 'o', 'c', 's'}) {
		t.Fatalf("name is not a string8 after the identity: %x", buf.Bytes())
	}
	var out Ref
	if _, err := out.ReadFrom(&buf); err != nil {
		t.Fatal(err)
	}
	if !out.VFS.IsEqual(in.VFS) || out.Name != in.Name {
		t.Fatalf("round trip changed the ref: %+v", out)
	}

	j, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var fromJSON Ref
	if err := json.Unmarshal(j, &fromJSON); err != nil {
		t.Fatal(err)
	}
	if !fromJSON.VFS.IsEqual(in.VFS) || fromJSON.Name != in.Name {
		t.Fatalf("json round trip changed the ref: %+v", fromJSON)
	}
}

func TestRefIsValid(t *testing.T) {
	id := astral.GenerateIdentity()
	for _, tc := range []struct {
		name string
		ref  *Ref
		want bool
	}{
		{"valid", &Ref{VFS: id, Name: "docs"}, true},
		{"default", &Ref{VFS: id, Name: DefaultName}, true},
		{"nil ref", nil, false},
		{"nil identity", &Ref{Name: "docs"}, false},
		{"zero identity", &Ref{VFS: &astral.Identity{}, Name: "docs"}, false},
		{"empty name", &Ref{VFS: id}, false},
		{"invalid name", &Ref{VFS: id, Name: "a/b"}, false},
	} {
		if got := tc.ref.IsValid(); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestTypesRegistered(t *testing.T) {
	for _, name := range []string{
		"mod.vfs.entry", "mod.vfs.info", "mod.vfs.ref",
		"mod.vfs.read_action", "mod.vfs.write_action", "mod.vfs.manage_action", "mod.vfs.owner_role",
		"mod.vfs.watch_event", "mod.vfs.add_watch", "mod.vfs.watch_descriptor", "mod.vfs.rm_watch",
	} {
		if astral.New(name) == nil {
			t.Errorf("%s is not registered", name)
		}
	}
}

func TestMethodNames(t *testing.T) {
	want := []string{
		"vfs.ls", "vfs.stat", "vfs.statfs", "vfs.read", "vfs.write", "vfs.mkdir",
		"vfs.move", "vfs.remove", "vfs.touch", "vfs.volumes", "vfs.create", "vfs.set_quota",
		"vfs.set_evaluator", "vfs.authorize", "vfs.chtimes", "vfs.watch",
	}
	got := []string{
		MethodLs, MethodStat, MethodStatfs, MethodRead, MethodWrite, MethodMkdir,
		MethodMove, MethodRemove, MethodTouch, MethodVolumes, MethodCreate, MethodSetQuota,
		MethodSetEvaluator, MethodAuthorize, MethodChtimes, MethodWatch,
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %q, want %q", got[i], want[i])
		}
	}
}
