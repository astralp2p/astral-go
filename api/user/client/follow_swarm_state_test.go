package user

import (
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/user"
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

// refOf returns the ref of o as a SwarmState entry.
func refOf(t *testing.T, o astral.Object) *user.SwarmStateRef {
	t.Helper()
	return &user.SwarmStateRef{Kind: o.ObjectType(), ID: objectID(t, o)}
}

// nameOf returns what the target sends for ref: its name as a String16.
func nameOf(ref *user.SwarmStateRef) *astral.String16 {
	return astral.NewString16(ref.Name())
}

// The client sends the follow flag the op binds. Without follow the stream
// ends at the snapshot's eos; with follow a nil marks that eos and the live
// refs come after it. Each name the target sends reaches the caller as a ref.
func TestFollowClientSendsFollowFlag(t *testing.T) {
	snapshot := []*user.SwarmStateRef{
		refOf(t, astral.NewString8("entry a")),
		refOf(t, astral.NewString16("entry b")),
	}
	added := refOf(t, astral.NewString8("entry c"))

	for _, follow := range []bool{false, true} {
		t.Run(fmt.Sprint("follow=", follow), func(t *testing.T) {
			bound := make(chan bool, 1)
			c := clientForOp(t, "user.follow_swarm_state", func(_ *astral.Context, q *routing.IncomingQuery, args followArgs) error {
				bound <- args.Follow

				ch := q.Accept()
				defer ch.Close()

				replies := []astral.Object{nameOf(snapshot[0]), nameOf(snapshot[1]), &astral.EOS{}}
				if args.Follow {
					replies = append(replies, nameOf(added), &astral.EOS{})
				}
				for _, o := range replies {
					if err := ch.Send(o); err != nil {
						return err
					}
				}
				return nil
			})

			refs, errPtr := c.FollowSwarmState(astral.NewContext(nil), follow)
			var got []*user.SwarmStateRef
			for ref := range refs {
				got = append(got, ref)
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
			checkRefs(t, got, want)
		})
	}
}

// checkRefs fails t unless got holds want in order, with a nil where want has
// one.
func checkRefs(t *testing.T, got, want []*user.SwarmStateRef) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v; want %v", got, want)
	}
	for i := range want {
		if (got[i] == nil) != (want[i] == nil) ||
			(want[i] != nil && (got[i].Kind != want[i].Kind || !got[i].ID.IsEqual(want[i].ID))) {
			t.Fatalf("ref %d: got %+v; want %+v", i, got[i], want[i])
		}
	}
}

// followFrom follows a target that sends replies and then closes the stream,
// and returns the refs the caller got and the error the call set.
func followFrom(t *testing.T, follow bool, replies ...astral.Object) ([]*user.SwarmStateRef, error) {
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

	refs, errPtr := c.FollowSwarmState(astral.NewContext(nil), follow)
	var got []*user.SwarmStateRef
	for ref := range refs {
		got = append(got, ref)
	}
	return got, *errPtr
}

// A target that closes the stream before the eos that ends it cuts the
// stream: the caller gets the refs sent so far, then io.ErrUnexpectedEOF, so
// it does not take a cut snapshot for a whole one. With follow, a stream cut
// after the snapshot's eos is cut too.
func TestFollowClientReportsACutStream(t *testing.T) {
	ref := refOf(t, astral.NewString8("entry a"))

	for _, tc := range []struct {
		follow  bool
		replies []astral.Object
		want    []*user.SwarmStateRef
	}{
		{follow: false, replies: []astral.Object{nameOf(ref)}, want: []*user.SwarmStateRef{ref}},
		{follow: true, replies: []astral.Object{nameOf(ref), &astral.EOS{}}, want: []*user.SwarmStateRef{ref, nil}},
	} {
		t.Run(fmt.Sprint("follow=", tc.follow), func(t *testing.T) {
			got, err := followFrom(t, tc.follow, tc.replies...)
			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("err = %v; want %v", err, io.ErrUnexpectedEOF)
			}
			checkRefs(t, got, tc.want)
		})
	}
}

// A refusal reaches the caller as the call's error, with no refs.
func TestFollowClientReturnsTheRefusal(t *testing.T) {
	got, err := followFrom(t, true, auth.ErrNotPermitted)
	if err == nil || err.Error() != auth.ErrNotPermitted.Error() {
		t.Fatalf("err = %v; want %q", err, auth.ErrNotPermitted)
	}
	checkRefs(t, got, nil)
}

// A name that user.ParseSwarmStateRef refuses ends the stream with its error:
// the caller gets the refs before it and none after it. The old wire, a bare
// object ID, is no name and ends the stream too.
func TestFollowClientEndsAtAnUnparsableName(t *testing.T) {
	ref := refOf(t, astral.NewString8("entry a"))
	after := nameOf(refOf(t, astral.NewString8("entry b")))

	for name, bad := range map[string]astral.Object{
		"no kind":   astral.NewString16(ref.ID.String()),
		"no id":     astral.NewString16("mod.auth.signed_contract/not-an-id"),
		"object id": ref.ID,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := followFrom(t, false, nameOf(ref), bad, after, &astral.EOS{})
			if err == nil {
				t.Fatal("err = nil; want the stream ended at the bad name")
			}
			checkRefs(t, got, []*user.SwarmStateRef{ref})
		})
	}
}

// A query that fails yields a channel that is already closed, so a caller
// that ranges over it before it reads the error does not block, and the
// error is set.
func TestFollowClientClosesTheChannelWhenTheQueryFails(t *testing.T) {
	c := clientForOp(t, "user.other_op", func(_ *astral.Context, q *routing.IncomingQuery) error {
		return q.Reject()
	})

	refs, errPtr := c.FollowSwarmState(astral.NewContext(nil), true)
	select {
	case ref, ok := <-refs:
		if ok {
			t.Fatalf("got ref %v; want a closed channel", ref)
		}
	default:
		t.Fatal("channel is open; want it closed when the call returns")
	}
	if *errPtr == nil {
		t.Fatal("err = nil; want the query's error")
	}
}
