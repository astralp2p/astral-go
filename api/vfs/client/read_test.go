package vfs

import (
	"bytes"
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
	VFS   *astral.Identity
	Name  *string
	Path  string
	Limit uint64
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

// The client sends the VFS, the path and the limit the op binds, and returns
// the raw bytes the op answers, up to the limit when the op answers more.
func TestReadSendsArgsAndReturnsContent(t *testing.T) {
	vfsID := astral.GenerateIdentity()
	content := []byte("entry bytes")
	c := clientForRead(t, func(q *routing.IncomingQuery, args readArgs) error {
		if !args.VFS.IsEqual(vfsID) || args.Name != nil || args.Path != "/swarmstate/k/x" || args.Limit != 7 {
			return q.Reject()
		}
		conn := q.AcceptRaw()
		defer conn.Close()
		_, err := conn.Write(content)
		return err
	})

	got, err := c.Read(astral.NewContext(nil), vfsID, "/swarmstate/k/x", 7)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if want := content[:7]; !bytes.Equal(got, want) {
		t.Fatalf("Read = %q; want %q", got, want)
	}
}

// A rejected query returns an error and no content.
func TestReadReturnsRejection(t *testing.T) {
	c := clientForRead(t, func(q *routing.IncomingQuery, _ readArgs) error { return q.Reject() })

	got, err := c.Read(astral.NewContext(nil), astral.GenerateIdentity(), "/a", 0)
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
	if _, err := c.WithName("docs").Read(ctx, astral.GenerateIdentity(), "/a", 0); err != nil {
		t.Fatalf("Read with name: %v", err)
	}
	if _, err := c.Read(ctx, astral.GenerateIdentity(), "/a", 0); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(names) != 2 || names[0] == nil || *names[0] != "docs" || names[1] != nil {
		t.Fatalf("sent names %v; want docs, then none", names)
	}
}
