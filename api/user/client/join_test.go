package user

import (
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/routing"
)

// joinArgs mirrors the arguments user.join takes: the carrier and the powers
// the target asks for, a comma list. The op binder skips a key it does not
// declare, so a client that names the powers anything else leaves Powers empty.
type joinArgs struct {
	Node   string `query:"required"`
	Powers string
}

// The client sends the carrier and the powers the op binds, a comma list left
// out when there are none, and returns the membership the target sends.
func TestJoinClientSendsNodeAndPowers(t *testing.T) {
	for _, powers := range [][]string{nil, {"manage_swarm"}, {"manage_swarm", "manage_user_data"}} {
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

		got, err := c.Join(astral.NewContext(nil), carrier, powers)
		if err != nil {
			t.Fatalf("Join(%v): %v", powers, err)
		}

		args := <-bound
		parsed, err := user.ParsePowers(args.Powers)
		if args.Node != carrier || err != nil || !slices.Equal(parsed, powers) {
			t.Fatalf("Join(%v): op bound node=%q powers=%q (%v); want %q %v", powers, args.Node, args.Powers, err, carrier, powers)
		}
		if _, ok := (<-sent)["powers"]; ok != (len(powers) > 0) {
			t.Fatalf("Join(%v): powers argument sent = %v", powers, ok)
		}
		if got == nil || !objectID(t, got).IsEqual(objectID(t, membership)) {
			t.Fatalf("got %v; want the membership the target sent", got)
		}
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
			got, err := clientSending(t, user.OpJoin, tc.replies...).Join(astral.NewContext(nil), "carrier", nil)
			if got != nil {
				t.Fatalf("got %v; want no membership", got)
			}
			if !errors.Is(err, tc.want) && (err == nil || err.Error() != tc.want.Error()) {
				t.Fatalf("err = %v; want %v", err, tc.want)
			}
		})
	}
}
