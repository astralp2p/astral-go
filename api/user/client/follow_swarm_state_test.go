package user

import (
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/routing"
)

// followArgs mirrors the arguments the sync ticket gives
// user.follow_swarm_state. The op binder skips a key it does not declare, so
// a client that names the flag anything else leaves Follow false.
type followArgs struct {
	Follow bool
	Out    string
}

// clientForOp routes name to handler in-process, under the literal name
// astrald serves, so the client's constant must match it.
func clientForOp(t *testing.T, name string, handler any) *Client {
	t.Helper()

	ops := routing.NewOpRouter()
	op, err := routing.NewOp(handler)
	if err != nil {
		t.Fatalf("NewOp: %v", err)
	}
	if err = ops.AddOp(name, op); err != nil {
		t.Fatalf("AddOp: %v", err)
	}

	id := astral.GenerateIdentity()
	return New(id, astrald.New(&localRouter{inner: ops, id: id}))
}

// The client sends the follow flag the op binds. Without follow the stream
// ends at the snapshot's eos; with follow a nil marks that eos and the live IDs
// come after it.
func TestFollowClientSendsFollowFlag(t *testing.T) {
	snapshot := []*astral.ObjectID{
		objectID(t, astral.NewString8("entry a")),
		objectID(t, astral.NewString8("entry b")),
	}
	added := objectID(t, astral.NewString8("entry c"))

	for _, follow := range []bool{false, true} {
		t.Run(fmt.Sprint("follow=", follow), func(t *testing.T) {
			bound := make(chan bool, 1)
			c := clientForOp(t, "user.follow_swarm_state", func(_ *astral.Context, q *routing.IncomingQuery, args followArgs) error {
				bound <- args.Follow

				ch := q.Accept()
				defer ch.Close()

				replies := []astral.Object{snapshot[0], snapshot[1], &astral.EOS{}}
				if args.Follow {
					replies = append(replies, added, &astral.EOS{})
				}
				for _, o := range replies {
					if err := ch.Send(o); err != nil {
						return err
					}
				}
				return nil
			})

			ids, errPtr := c.FollowSwarmState(astral.NewContext(nil), follow)
			var got []*astral.ObjectID
			for id := range ids {
				got = append(got, id)
			}
			if *errPtr != nil {
				t.Fatalf("FollowSwarmState: %v", *errPtr)
			}

			if b := <-bound; b != follow {
				t.Fatalf("op bound follow=%v; want %v", b, follow)
			}

			want := snapshot
			if follow {
				want = append(append(want[:len(want):len(want)], nil), added)
			}
			checkIDs(t, got, want)
		})
	}
}

// checkIDs fails t unless got holds want in order, with a nil where want has
// one.
func checkIDs(t *testing.T, got, want []*astral.ObjectID) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v; want %v", got, want)
	}
	for i := range want {
		if (got[i] == nil) != (want[i] == nil) || (want[i] != nil && !got[i].IsEqual(want[i])) {
			t.Fatalf("ID %d: got %v; want %v", i, got[i], want[i])
		}
	}
}

// followFrom follows a target that sends replies and then closes the stream,
// and returns the IDs the caller got and the error the call set.
func followFrom(t *testing.T, follow bool, replies ...astral.Object) ([]*astral.ObjectID, error) {
	t.Helper()
	c := clientForOp(t, "user.follow_swarm_state", func(_ *astral.Context, q *routing.IncomingQuery, _ followArgs) error {
		ch := q.Accept()
		defer ch.Close()
		for _, o := range replies {
			if err := ch.Send(o); err != nil {
				return err
			}
		}
		return nil
	})

	ids, errPtr := c.FollowSwarmState(astral.NewContext(nil), follow)
	var got []*astral.ObjectID
	for id := range ids {
		got = append(got, id)
	}
	return got, *errPtr
}

// A target that closes the stream before the eos that ends it cuts the
// stream: the caller gets the IDs sent so far, then io.ErrUnexpectedEOF, so
// it does not take a cut snapshot for a whole one. With follow, a stream cut
// after the snapshot's eos is cut too.
func TestFollowClientReportsACutStream(t *testing.T) {
	id := objectID(t, astral.NewString8("entry a"))

	for _, tc := range []struct {
		follow  bool
		replies []astral.Object
		want    []*astral.ObjectID
	}{
		{follow: false, replies: []astral.Object{id}, want: []*astral.ObjectID{id}},
		{follow: true, replies: []astral.Object{id, &astral.EOS{}}, want: []*astral.ObjectID{id, nil}},
	} {
		t.Run(fmt.Sprint("follow=", tc.follow), func(t *testing.T) {
			got, err := followFrom(t, tc.follow, tc.replies...)
			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("err = %v; want %v", err, io.ErrUnexpectedEOF)
			}
			checkIDs(t, got, tc.want)
		})
	}
}

// A refusal reaches the caller as the call's error, with no IDs.
func TestFollowClientReturnsTheRefusal(t *testing.T) {
	got, err := followFrom(t, true, auth.ErrNotPermitted)
	if err == nil || err.Error() != auth.ErrNotPermitted.Error() {
		t.Fatalf("err = %v; want %q", err, auth.ErrNotPermitted)
	}
	checkIDs(t, got, nil)
}

// A query that fails yields a channel that is already closed, so a caller
// that ranges over it before it reads the error does not block, and the
// error is set.
func TestFollowClientClosesTheChannelWhenTheQueryFails(t *testing.T) {
	c := clientForOp(t, "user.other_op", func(_ *astral.Context, q *routing.IncomingQuery) error {
		return q.Reject()
	})

	ids, errPtr := c.FollowSwarmState(astral.NewContext(nil), true)
	select {
	case id, ok := <-ids:
		if ok {
			t.Fatalf("got ID %v; want a closed channel", id)
		}
	default:
		t.Fatal("channel is open; want it closed when the call returns")
	}
	if *errPtr == nil {
		t.Fatal("err = nil; want the query's error")
	}
}
