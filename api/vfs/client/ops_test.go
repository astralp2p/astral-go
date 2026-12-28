package vfs

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/routing"
)

// opArgs holds every argument the ops of this file bind in astrald. An
// argument the client did not send stays nil.
type opArgs struct {
	VFS       *astral.Identity
	Name      *string
	Path      *string
	From      *string
	To        *string
	Recursive *bool
	Endpoint  *string
}

// clientForOp returns a client of a stub that serves the one op method.
//
// note: a test passes the method as a literal, so a wrong Method constant
// fails there.
func clientForOp(t *testing.T, method string, handler func(q *routing.IncomingQuery, args opArgs) error) *Client {
	t.Helper()
	ops := routing.NewOpRouter()
	op, err := routing.NewOp(func(_ *astral.Context, q *routing.IncomingQuery, args opArgs) error {
		return handler(q, args)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ops.AddOp(method, op); err != nil {
		t.Fatal(err)
	}
	id := astral.GenerateIdentity()
	return New(id, astrald.New(&localRouter{inner: ops, id: id}))
}

func ptr[T any](v T) *T { return &v }

func equalPtr[T comparable](a, b *T) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// opCases are the methods that answer objects, each with the arguments its op
// must receive from a client named docs and the objects that answer it.
var opCases = []struct {
	method string
	want   opArgs
	answer []astral.Object
	call   func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error
}{
	{
		method: "vfs.create",
		want:   opArgs{Name: ptr("docs")},
		answer: []astral.Object{&astral.Ack{}},
		call: func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error {
			return c.Create(ctx, vfsID)
		},
	},
	{
		method: "vfs.set_evaluator",
		want:   opArgs{Endpoint: ptr("astral://app:vfs.authorize")},
		answer: []astral.Object{&astral.Ack{}},
		call: func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error {
			return c.SetEvaluator(ctx, vfsID, "astral://app:vfs.authorize")
		},
	},
	{
		method: "vfs.ls",
		want:   opArgs{Name: ptr("docs"), Path: ptr("/a")},
		answer: []astral.Object{&astral.EOS{}},
		call: func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error {
			_, err := c.Ls(ctx, vfsID, "/a")
			return err
		},
	},
	{
		method: "vfs.stat",
		want:   opArgs{Name: ptr("docs"), Path: ptr("/a")},
		answer: []astral.Object{&vfs.Entry{Name: "a"}},
		call: func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error {
			_, err := c.Stat(ctx, vfsID, "/a")
			return err
		},
	},
	{
		method: "vfs.remove",
		want:   opArgs{Name: ptr("docs"), Path: ptr("/a"), Recursive: ptr(true)},
		answer: []astral.Object{&astral.Ack{}},
		call: func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error {
			return c.Remove(ctx, vfsID, "/a", true)
		},
	},
	{
		method: "vfs.remove",
		want:   opArgs{Name: ptr("docs"), Path: ptr("/a"), Recursive: ptr(false)},
		answer: []astral.Object{&astral.Ack{}},
		call: func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error {
			return c.Remove(ctx, vfsID, "/a", false)
		},
	},
	{
		method: "vfs.statfs",
		want:   opArgs{Name: ptr("docs")},
		answer: []astral.Object{&vfs.Info{Name: "docs"}},
		call: func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error {
			_, err := c.Statfs(ctx, vfsID)
			return err
		},
	},
	{
		method: "vfs.mkdir",
		want:   opArgs{Name: ptr("docs"), Path: ptr("/a")},
		answer: []astral.Object{&astral.Ack{}},
		call: func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error {
			return c.Mkdir(ctx, vfsID, "/a")
		},
	},
	{
		method: "vfs.move",
		want:   opArgs{Name: ptr("docs"), From: ptr("/a"), To: ptr("/b")},
		answer: []astral.Object{&vfs.Entry{Name: "b"}},
		call: func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error {
			_, err := c.Move(ctx, vfsID, "/a", "/b")
			return err
		},
	},
	{
		method: "vfs.touch",
		want:   opArgs{Name: ptr("docs"), Path: ptr("/a")},
		answer: []astral.Object{&vfs.Entry{Name: "a"}},
		call: func(c *Client, ctx *astral.Context, vfsID *astral.Identity) error {
			_, err := c.Touch(ctx, vfsID, "/a")
			return err
		},
	},
}

// Each method sends the arguments its op takes. It sends the VFS name only
// when the client has one and the op takes one.
func TestOpsSendTheirArgs(t *testing.T) {
	for _, tc := range opCases {
		t.Run(tc.method, func(t *testing.T) {
			vfsID := astral.GenerateIdentity()
			var got opArgs
			c := clientForOp(t, tc.method, func(q *routing.IncomingQuery, args opArgs) error {
				got = args
				ch := q.Accept()
				defer ch.Close()
				for _, o := range tc.answer {
					if err := ch.Send(o); err != nil {
						return err
					}
				}
				return nil
			})

			unnamed := tc.want
			unnamed.Name = nil
			for _, call := range []struct {
				client *Client
				want   opArgs
			}{{c.WithName("docs"), tc.want}, {c, unnamed}} {
				if err := tc.call(call.client, astral.NewContext(nil), vfsID); err != nil {
					t.Fatalf("call: %v", err)
				}
				want := call.want
				if !got.VFS.IsEqual(vfsID) || !equalPtr(got.Name, want.Name) || !equalPtr(got.Path, want.Path) ||
					!equalPtr(got.From, want.From) || !equalPtr(got.To, want.To) ||
					!equalPtr(got.Recursive, want.Recursive) || !equalPtr(got.Endpoint, want.Endpoint) {
					t.Fatalf("sent %+v; want %+v", got, want)
				}
			}
		})
	}
}

// An error the node answers comes back as that error, and a stream that ends
// with no answer is an error too.
func TestOpsReturnTheNodesError(t *testing.T) {
	for _, tc := range opCases {
		t.Run(tc.method, func(t *testing.T) {
			c := clientForOp(t, tc.method, func(q *routing.IncomingQuery, _ opArgs) error {
				ch := q.Accept()
				defer ch.Close()
				return ch.Send(astral.NewError(vfs.ErrNotPermitted.Error()))
			})
			err := tc.call(c, astral.NewContext(nil), astral.GenerateIdentity())
			if err == nil || err.Error() != vfs.ErrNotPermitted.Error() {
				t.Fatalf("refused call = %v; want %v", err, vfs.ErrNotPermitted)
			}

			c = clientForOp(t, tc.method, func(q *routing.IncomingQuery, _ opArgs) error {
				return q.Accept().Close()
			})
			err = tc.call(c, astral.NewContext(nil), astral.GenerateIdentity())
			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("unanswered call = %v; want %v", err, io.ErrUnexpectedEOF)
			}
		})
	}
}

// endingRouter ends the caller's context as soon as the query is accepted.
type endingRouter struct {
	*localRouter
	end context.CancelFunc
}

func (r *endingRouter) RouteQuery(ctx *astral.Context, q *astral.InFlightQuery) (astral.Conn, error) {
	defer r.end()
	return r.localRouter.RouteQuery(ctx, q)
}

// A call that its context ends returns the error of the context.
func TestOpsEndWithTheirContext(t *testing.T) {
	for _, tc := range opCases {
		t.Run(tc.method, func(t *testing.T) {
			std, cancel := context.WithCancel(context.Background())
			c := clientForOp(t, tc.method, func(q *routing.IncomingQuery, _ opArgs) error {
				ch := q.Accept()
				defer ch.Close()
				_, err := ch.Receive() // blocks until the client closes its side
				return err
			})
			c.astral = astrald.New(&endingRouter{c.astral.Router.(*localRouter), cancel})

			if err := tc.call(c, astral.NewContext(std), astral.GenerateIdentity()); !errors.Is(err, context.Canceled) {
				t.Fatalf("cancelled call = %v; want %v", err, context.Canceled)
			}
		})
	}
}

// Ls returns every entry up to eos in the order sent, and no entries when the
// stream ends before it.
func TestLsReturnsEveryEntry(t *testing.T) {
	names := []astral.String8{"a", "b", "c"}
	for _, eos := range []bool{true, false} {
		c := clientForOp(t, "vfs.ls", func(q *routing.IncomingQuery, _ opArgs) error {
			ch := q.Accept()
			defer ch.Close()
			for _, name := range names {
				if err := ch.Send(&vfs.Entry{Name: name}); err != nil {
					return err
				}
			}
			if !eos {
				return nil
			}
			return ch.Send(&astral.EOS{})
		})

		entries, err := c.Ls(astral.NewContext(nil), astral.GenerateIdentity(), "/")
		if !eos {
			if !errors.Is(err, io.ErrUnexpectedEOF) || entries != nil {
				t.Fatalf("cut stream: Ls = %v, %v; want no entries and %v", entries, err, io.ErrUnexpectedEOF)
			}
			continue
		}
		if err != nil || len(entries) != len(names) {
			t.Fatalf("Ls = %v, %v; want %v entries", entries, err, len(names))
		}
		for i, name := range names {
			if entries[i].Name != name {
				t.Fatalf("entry %d is %q; want %q", i, entries[i].Name, name)
			}
		}
	}
}

// Stat, Move and Touch return the entry the node answers.
func TestEntryOpsReturnTheEntry(t *testing.T) {
	want := &vfs.Entry{Name: "docs", ID: astral.ObjectID{Size: 5}, Flags: vfs.FlagFolder}
	for method, call := range map[string]func(c *Client, ctx *astral.Context, vfsID *astral.Identity) (*vfs.Entry, error){
		"vfs.stat": func(c *Client, ctx *astral.Context, vfsID *astral.Identity) (*vfs.Entry, error) {
			return c.Stat(ctx, vfsID, "/docs")
		},
		"vfs.move": func(c *Client, ctx *astral.Context, vfsID *astral.Identity) (*vfs.Entry, error) {
			return c.Move(ctx, vfsID, "/old", "/docs")
		},
		"vfs.touch": func(c *Client, ctx *astral.Context, vfsID *astral.Identity) (*vfs.Entry, error) {
			return c.Touch(ctx, vfsID, "/docs")
		},
	} {
		t.Run(method, func(t *testing.T) {
			c := clientForOp(t, method, func(q *routing.IncomingQuery, _ opArgs) error {
				ch := q.Accept()
				defer ch.Close()
				return ch.Send(want)
			})

			got, err := call(c, astral.NewContext(nil), astral.GenerateIdentity())
			if err != nil {
				t.Fatalf("call: %v", err)
			}
			if got.Name != want.Name || got.ID != want.ID || got.Flags != want.Flags {
				t.Fatalf("entry = %+v; want %+v", got, want)
			}
		})
	}
}

// Statfs returns the facts the node answers.
func TestStatfsReturnsTheInfo(t *testing.T) {
	want := &vfs.Info{
		VFS:       astral.GenerateIdentity(),
		Name:      "docs",
		Root:      astral.ObjectID{Size: 5},
		Usage:     10,
		Quota:     20,
		VFSUsage:  3,
		VFSInodes: 4,
	}
	c := clientForOp(t, "vfs.statfs", func(q *routing.IncomingQuery, _ opArgs) error {
		ch := q.Accept()
		defer ch.Close()
		return ch.Send(want)
	})

	got, err := c.Statfs(astral.NewContext(nil), want.VFS)
	if err != nil {
		t.Fatalf("Statfs: %v", err)
	}
	if !got.VFS.IsEqual(want.VFS) || got.Name != want.Name || got.Root != want.Root || got.Usage != want.Usage ||
		got.Quota != want.Quota || got.VFSUsage != want.VFSUsage || got.VFSInodes != want.VFSInodes {
		t.Fatalf("Statfs = %+v; want %+v", got, want)
	}
}
