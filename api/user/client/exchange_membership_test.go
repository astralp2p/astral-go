package user

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/routing"
)

// exchangeNode reads the one Membership the caller sends, records it and
// answers reply, standing in for the node.
type exchangeNode struct {
	got   chan astral.Object
	reply astral.Object
}

func (n *exchangeNode) Exchange(_ *astral.Context, q *routing.IncomingQuery) error {
	ch := q.Accept()
	defer ch.Close()

	obj, err := ch.Receive()
	if err != nil {
		return err
	}
	n.got <- obj

	if n.reply == nil {
		return nil
	}
	return ch.Send(n.reply)
}

// The client sends its Membership, with no argument, and returns the one the
// target answers.
func TestExchangeMembershipSendsMineAndReadsTheirs(t *testing.T) {
	mine := signedMembership(t, astral.GenerateIdentity(), 1)
	theirs := signedMembership(t, astral.GenerateIdentity(), 2)

	args := make(chan map[string]string, 1)
	node := &exchangeNode{got: make(chan astral.Object, 1), reply: theirs}
	c := clientForOp(t, user.OpExchangeMembership, func(ctx *astral.Context, q *routing.IncomingQuery) error {
		args <- sentArgs(q)
		return node.Exchange(ctx, q)
	})

	got, err := c.ExchangeMembership(astral.NewContext(nil), mine)
	if err != nil {
		t.Fatalf("ExchangeMembership: %v", err)
	}
	if got == nil || !objectID(t, got).IsEqual(objectID(t, theirs)) {
		t.Fatalf("got %v; want the target's membership", got)
	}

	if a := <-args; len(a) != 0 {
		t.Fatalf("client sent args %v; want none", a)
	}
	select {
	case obj := <-node.got:
		sent, ok := obj.(*auth.SignedContract)
		if !ok || !objectID(t, sent).IsEqual(objectID(t, mine)) {
			t.Fatalf("target read %v; want the caller's membership", obj)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the op was never called")
	}
}

// A refusal returns as the error with no membership, and a stream cut before
// the answer is an unexpected end.
func TestExchangeMembershipEnds(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply astral.Object
		want  error
	}{
		{"refusal", auth.ErrNotPermitted, auth.ErrNotPermitted},
		{"cut", nil, io.ErrUnexpectedEOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &exchangeNode{got: make(chan astral.Object, 1), reply: tc.reply}
			c := clientForOp(t, user.OpExchangeMembership, node.Exchange)

			got, err := c.ExchangeMembership(astral.NewContext(nil), signedMembership(t, astral.GenerateIdentity(), 1))
			if got != nil {
				t.Fatalf("got %v; want no membership", got)
			}
			if !errors.Is(err, tc.want) && (err == nil || err.Error() != tc.want.Error()) {
				t.Fatalf("err = %v; want %v", err, tc.want)
			}
		})
	}
}
