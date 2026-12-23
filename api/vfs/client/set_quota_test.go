package vfs

import (
	"testing"

	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/routing"
)

// setQuotaArgs mirrors the arguments astrald's vfs.set_quota binds: the
// identity and three optional limits, and no name.
type setQuotaArgs struct {
	VFS    *astral.Identity
	Name   *string
	Bytes  *uint64
	Inodes *uint64
	// why: the default key of VFSes is vf_ses, so the key is named.
	VFSes *uint64 `query:"key:vfses"`
}

func clientForSetQuota(t *testing.T, handler func(q *routing.IncomingQuery, args setQuotaArgs) error) *Client {
	t.Helper()
	ops := routing.NewOpRouter()
	op, err := routing.NewOp(func(_ *astral.Context, q *routing.IncomingQuery, args setQuotaArgs) error {
		return handler(q, args)
	})
	if err != nil {
		t.Fatal(err)
	}
	// note: the literal is spelled out, so a wrong MethodSetQuota fails here.
	if err = ops.AddOp("vfs.set_quota", op); err != nil {
		t.Fatal(err)
	}
	id := astral.GenerateIdentity()
	return New(id, astrald.New(&localRouter{inner: ops, id: id}))
}

func u64(v uint64) *uint64 { return &v }

// The client sends the identity and only the limits it is given, never a
// name, and returns nil on ack.
func TestSetQuotaSendsOnlyGivenLimits(t *testing.T) {
	vfsID := astral.GenerateIdentity()
	var got []setQuotaArgs
	c := clientForSetQuota(t, func(q *routing.IncomingQuery, args setQuotaArgs) error {
		got = append(got, args)
		return q.Accept().Send(&astral.Ack{})
	})

	ctx := astral.NewContext(nil)
	if err := c.WithName("docs").SetQuota(ctx, vfsID, Limits{Bytes: u64(10), VFSes: u64(0)}); err != nil {
		t.Fatalf("SetQuota: %v", err)
	}
	if err := c.SetQuota(ctx, vfsID, Limits{Inodes: u64(3)}); err != nil {
		t.Fatalf("SetQuota: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("the op ran %d times, want 2", len(got))
	}
	a := got[0]
	if !a.VFS.IsEqual(vfsID) || a.Name != nil || a.Bytes == nil || *a.Bytes != 10 ||
		a.Inodes != nil || a.VFSes == nil || *a.VFSes != 0 {
		t.Fatalf("first call sent %+v; want vfs, bytes=10, vfses=0, no inodes and no name", a)
	}
	b := got[1]
	if !b.VFS.IsEqual(vfsID) || b.Name != nil || b.Bytes != nil || b.Inodes == nil || *b.Inodes != 3 || b.VFSes != nil {
		t.Fatalf("second call sent %+v; want vfs and inodes=3 only", b)
	}
}

// An error the node answers comes back as that error.
func TestSetQuotaReturnsTheNodesError(t *testing.T) {
	c := clientForSetQuota(t, func(q *routing.IncomingQuery, _ setQuotaArgs) error {
		return q.Accept().Send(astral.NewError(vfs.ErrNotPermitted.Error()))
	})

	err := c.SetQuota(astral.NewContext(nil), astral.GenerateIdentity(), Limits{Bytes: u64(1)})
	if err == nil || err.Error() != vfs.ErrNotPermitted.Error() {
		t.Fatalf("SetQuota = %v; want %v", err, vfs.ErrNotPermitted)
	}
}
