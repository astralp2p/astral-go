package vfs

import (
	"testing"

	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/query"
	"github.com/astralp2p/astral-go/lib/routing"
)

type localRouter struct {
	inner astral.Router
	id    *astral.Identity
}

func (r *localRouter) RouteQuery(ctx *astral.Context, q *astral.InFlightQuery) (astral.Conn, error) {
	return query.RouteInFlight(ctx, r.inner, q)
}

func (r *localRouter) GuestID() *astral.Identity { return r.id }
func (r *localRouter) HostID() *astral.Identity  { return r.id }

type readArgs struct {
	VFS    *astral.Identity
	Name   *string
	Path   string
	Offset uint64
	Limit  uint64
}

func clientForRead(t *testing.T, handler func(q *routing.IncomingQuery, args readArgs) error) *Client {
	t.Helper()
	ops := routing.NewOpRouter()
	op, err := routing.NewOp(func(_ *astral.Context, q *routing.IncomingQuery, args readArgs) error {
		return handler(q, args)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = ops.AddOp("vfs.read", op); err != nil {
		t.Fatal(err)
	}
	id := astral.GenerateIdentity()
	return New(id, astrald.New(&localRouter{inner: ops, id: id}))
}

// The client sends the VFS, the path, the offset and the limit the op binds,
// and returns the raw bytes the op answers, up to the limit when the op
// answers more.
func TestReadSendsArgsAndReturnsContent(t *testing.T) {
	content := []byte("entry bytes")
	for _, tc := range []struct {
		name          string
		offset, limit uint64
		want          string
	}{
		{"whole file", 0, 0, "entry bytes"},
		{"limit", 0, 7, "entry b"},
		{"offset", 6, 0, "bytes"},
		{"offset and limit", 6, 3, "byt"},
		{"offset at the end", 11, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vfsID := astral.GenerateIdentity()
			var sent readArgs
			c := clientForRead(t, func(q *routing.IncomingQuery, args readArgs) error {
				sent = args
				conn := q.AcceptRaw()
				defer conn.Close()
				// note: the stub ignores the limit, so the client must apply it.
				_, err := conn.Write(content[args.Offset:])
				return err
			})

			got, err := c.Read(astral.NewContext(nil), vfsID, "/swarmstate/k/x", tc.offset, tc.limit)
			if err != nil {
				t.Fatalf("Read: %v", err)
			}
			if !sent.VFS.IsEqual(vfsID) || sent.Name != nil || sent.Path != "/swarmstate/k/x" ||
				sent.Offset != tc.offset || sent.Limit != tc.limit {
				t.Fatalf("sent %+v; want the VFS, the path, offset %d, limit %d and no name", sent, tc.offset, tc.limit)
			}
			if string(got) != tc.want {
				t.Fatalf("Read = %q; want %q", got, tc.want)
			}
		})
	}
}

// A rejected query returns an error and no content.
func TestReadReturnsRejection(t *testing.T) {
	c := clientForRead(t, func(q *routing.IncomingQuery, _ readArgs) error { return q.Reject() })

	got, err := c.Read(astral.NewContext(nil), astral.GenerateIdentity(), "/a", 0, 0)
	if err == nil {
		t.Fatalf("Read = %q, nil; want the rejection", got)
	}
}

// A client with a name sends it; the client it was copied from still sends
// none.
func TestReadSendsName(t *testing.T) {
	var names []*string
	c := clientForRead(t, func(q *routing.IncomingQuery, args readArgs) error {
		names = append(names, args.Name)
		conn := q.AcceptRaw()
		return conn.Close()
	})

	ctx := astral.NewContext(nil)
	if _, err := c.WithName("docs").Read(ctx, astral.GenerateIdentity(), "/a", 0, 0); err != nil {
		t.Fatalf("Read with name: %v", err)
	}
	if _, err := c.Read(ctx, astral.GenerateIdentity(), "/a", 0, 0); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(names) != 2 || names[0] == nil || *names[0] != "docs" || names[1] != nil {
		t.Fatalf("sent names %v; want docs, then none", names)
	}
}
