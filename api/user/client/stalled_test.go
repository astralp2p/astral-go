package user

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/routing"
)

// stalledClient returns a client whose target accepts every user op, reads
// all the caller sends, and never answers, as a node does that hangs past the
// accept.
func stalledClient(t *testing.T) *Client {
	t.Helper()
	ops := routing.NewOpRouter()
	for _, name := range []string{
		user.OpBootstrap, user.OpContract, user.OpDeriveIdentity, user.OpExpel, user.OpInfo,
		user.OpJoin, user.OpAdopt, user.OpListExpelled, user.OpListSiblings, user.OpIntroduce,
		user.OpSwarmStatus, user.OpFollowSwarmState, user.OpReadSwarmStateEntry, user.OpExchangeMembership,
		user.OpSwarmRequests, user.OpAnswerRequest, user.OpCarryJoin, user.OpFileExpelRequest,
	} {
		op, err := routing.NewOp(func(_ *astral.Context, q *routing.IncomingQuery) error {
			conn := q.AcceptRaw()
			_, _ = io.Copy(io.Discard, conn)
			return conn.Close()
		})
		if err != nil {
			t.Fatalf("NewOp %s: %v", name, err)
		}
		if err := ops.AddOp(name, op); err != nil {
			t.Fatalf("AddOp %s: %v", name, err)
		}
	}
	id := astral.GenerateIdentity()
	return New(id, astrald.New(&localRouter{inner: ops, id: id}))
}

// Every call stops waiting on a target that accepted and never answers when
// its ctx ends, and says that ctx ended rather than handing back an empty
// answer.
func TestEveryCallEndsWithCtx(t *testing.T) {
	c := stalledClient(t)
	node := astral.GenerateIdentity()
	object, _ := astral.ResolveObjectID(astral.NewString8("entry"))

	calls := map[string]func(*astral.Context) error{
		"Bootstrap":      func(ctx *astral.Context) error { _, err := c.Bootstrap(ctx, "some words", ""); return err },
		"Contract":       func(ctx *astral.Context) error { _, err := c.Contract(ctx); return err },
		"DeriveIdentity": func(ctx *astral.Context) error { _, err := c.DeriveIdentity(ctx, "", ""); return err },
		"Expel":          func(ctx *astral.Context) error { _, err := c.Expel(ctx, node); return err },
		"Info":           func(ctx *astral.Context) error { _, err := c.Info(ctx); return err },
		"Join":           func(ctx *astral.Context) error { _, err := c.Join(ctx, node.String(), ""); return err },
		"Adopt":          func(ctx *astral.Context) error { _, err := c.Adopt(ctx, node.String(), ""); return err },
		"ListExpelled":   func(ctx *astral.Context) error { _, err := c.ListExpelled(ctx); return err },
		"ListSiblings":   func(ctx *astral.Context) error { _, err := c.ListSiblings(ctx, 0); return err },
		"Introduce":      func(ctx *astral.Context) error { return c.Introduce(ctx, node) },
		"SwarmStatus":    func(ctx *astral.Context) error { _, err := c.SwarmStatus(ctx); return err },
		"FollowSwarmState": func(ctx *astral.Context) error {
			ids, errPtr := c.FollowSwarmState(ctx, true)
			for range ids {
			}
			return *errPtr
		},
		"ReadSwarmStateEntry": func(ctx *astral.Context) error { _, err := c.ReadSwarmStateEntry(ctx, object); return err },
		"ReadSwarmStateEntries": func(ctx *astral.Context) error {
			return c.ReadSwarmStateEntries(ctx, []*astral.ObjectID{object}, func(astral.Object, error) {})
		},
		"ExchangeMembership": func(ctx *astral.Context) error {
			_, err := c.ExchangeMembership(ctx, signedMembership(t, node, 1))
			return err
		},
		"SwarmRequests": func(ctx *astral.Context) error {
			return c.SwarmRequests(ctx, func(*astral.ObjectID, user.RequestStatus, astral.Object) {})
		},
		"AnswerRequest": func(ctx *astral.Context) error { _, err := c.AnswerRequest(ctx, object, true, ""); return err },
		"FileExpelRequest": func(ctx *astral.Context) error {
			return c.FileExpelRequest(ctx, node, func(astral.Object) error { return nil })
		},
		"CarryJoin": func(ctx *astral.Context) error {
			return c.CarryJoin(ctx, "", func(astral.Object) (astral.Object, error) { return nil, nil })
		},
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := astral.NewContext(nil).WithTimeout(100 * time.Millisecond)
			defer cancel()

			done := make(chan error, 1)
			go func() { done <- call(ctx) }()

			select {
			case err := <-done:
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("err = %v; want context.DeadlineExceeded", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("still waiting on the node 5 s after ctx ended")
			}
		})
	}
}
