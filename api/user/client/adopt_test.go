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

// adoptArgs mirrors the arguments user.adopt takes: the node to bring in and
// the powers it is to hold, a comma list. The op binder skips a key it does not
// declare, so a client that names either anything else leaves it empty.
type adoptArgs struct {
	Node   string `query:"required"`
	Powers string
}

// The client sends the node and the powers the op binds, a comma list left out
// when there are none, and returns the membership the member sends.
func TestAdoptSendsNodeAndPowersAndReadsMembership(t *testing.T) {
	for _, powers := range [][]string{nil, {"manage_user_data"}, {"manage_swarm", "manage_user_data"}} {
		node := astral.GenerateIdentity().String()
		membership := signedMembership(t, astral.GenerateIdentity(), 1)

		bound := make(chan adoptArgs, 1)
		sent := make(chan map[string]string, 1)
		c := clientForOp(t, user.OpAdopt, func(_ *astral.Context, q *routing.IncomingQuery, args adoptArgs) error {
			bound <- args
			sent <- sentArgs(q)
			ch := q.Accept()
			defer ch.Close()
			return ch.Send(membership)
		})

		got, err := c.Adopt(astral.NewContext(nil), node, powers)
		if err != nil {
			t.Fatalf("Adopt(%v): %v", powers, err)
		}

		args := <-bound
		parsed, err := user.ParsePowers(args.Powers)
		if args.Node != node || err != nil || !slices.Equal(parsed, powers) {
			t.Fatalf("Adopt(%v): op bound node=%q powers=%q (%v); want %q %v", powers, args.Node, args.Powers, err, node, powers)
		}
		if _, ok := (<-sent)["powers"]; ok != (len(powers) > 0) {
			t.Fatalf("Adopt(%v): powers argument sent = %v", powers, ok)
		}
		if got == nil || !objectID(t, got).IsEqual(objectID(t, membership)) {
			t.Fatalf("got %v; want the membership the member sent", got)
		}
	}
}

// A refusal returns as the error, and a stream cut before the membership is an
// unexpected end, not a nil membership with a nil error.
func TestAdoptReturnsTheRefusal(t *testing.T) {
	for _, tc := range []struct {
		name    string
		replies []astral.Object
		want    error
	}{
		{"refusal", []astral.Object{user.ErrNoActiveContract}, user.ErrNoActiveContract},
		{"cut", nil, io.ErrUnexpectedEOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := clientSending(t, user.OpAdopt, tc.replies...).Adopt(astral.NewContext(nil), "node", nil)
			if got != nil {
				t.Fatalf("got %v; want no membership", got)
			}
			if !errors.Is(err, tc.want) && (err == nil || err.Error() != tc.want.Error()) {
				t.Fatalf("err = %v; want %v", err, tc.want)
			}
		})
	}
}
