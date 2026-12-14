package user

import (
	"errors"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/routing"
)

// joinArgs mirrors the argument user.join takes: the carrier.
type joinArgs struct {
	Node string `query:"required"`
}

// The client sends the carrier the op binds and nothing else, no tier among
// it, and returns the membership the target sends.
func TestJoinClientSendsNode(t *testing.T) {
	carrier := astral.GenerateIdentity().String()
	membership := signedMembership(t, astral.GenerateIdentity(), 1)

	bound := make(chan joinArgs, 1)
	sent := make(chan map[string]string, 1)
	c := clientForOp(t, user.OpJoin, func(_ *astral.Context, q *routing.IncomingQuery, args joinArgs) error {
		bound <- args
		sent <- sentArgs(q)
		ch := q.Accept()
		defer ch.Close()
		return ch.Send(membership)
	})

	got, err := c.Join(astral.NewContext(nil), carrier)
	if err != nil {
		t.Fatalf("Join: %v", err)
	}

	if args := <-bound; args.Node != carrier {
		t.Fatalf("op bound node=%q; want %q", args.Node, carrier)
	}
	if args := <-sent; len(args) != 1 {
		t.Fatalf("client sent %v; want node alone", args)
	}
	if got == nil || !objectID(t, got).IsEqual(objectID(t, membership)) {
		t.Fatalf("got %v; want the membership the target sent", got)
	}
}

// A refusal returns as the error, and a stream cut before the membership is an
// unexpected end, not a nil membership with a nil error.
func TestJoinClientEnds(t *testing.T) {
	for _, tc := range []struct {
		name    string
		replies []astral.Object
		want    error
	}{
		{"refusal", []astral.Object{user.ErrAlreadyClaimed}, user.ErrAlreadyClaimed},
		{"cut", nil, io.ErrUnexpectedEOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := clientSending(t, user.OpJoin, tc.replies...).Join(astral.NewContext(nil), "carrier")
			if got != nil {
				t.Fatalf("got %v; want no membership", got)
			}
			if !errors.Is(err, tc.want) && (err == nil || err.Error() != tc.want.Error()) {
				t.Fatalf("err = %v; want %v", err, tc.want)
			}
		})
	}
}
