package user

import (
	"fmt"
	"testing"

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
			if len(got) != len(want) {
				t.Fatalf("got %v; want %v", got, want)
			}
			for i := range want {
				if (got[i] == nil) != (want[i] == nil) || (want[i] != nil && !got[i].IsEqual(want[i])) {
					t.Fatalf("ID %d: got %v; want %v", i, got[i], want[i])
				}
			}
		})
	}
}
