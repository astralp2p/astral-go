package user

import (
	"errors"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/routing"
)

// adoptArgs mirrors the arguments user.adopt takes: the node to bring in and
// the tier it joins at. The op binder skips a key it does not declare, so a
// client that names either anything else leaves it empty.
type adoptArgs struct {
	Node string `query:"required"`
	Tier string `query:"required"`
}

// The client sends the node and the tier the op binds, and returns the
// membership the member sends.
func TestAdoptSendsNodeAndTierAndReadsMembership(t *testing.T) {
	node := astral.GenerateIdentity().String()
	membership := signedMembership(t, astral.GenerateIdentity(), 1)

	bound := make(chan adoptArgs, 1)
	c := clientForOp(t, user.OpAdopt, func(_ *astral.Context, q *routing.IncomingQuery, args adoptArgs) error {
		bound <- args
		ch := q.Accept()
		defer ch.Close()
		return ch.Send(membership)
	})

	got, err := c.Adopt(astral.NewContext(nil), node, user.TierTrusted)
	if err != nil {
		t.Fatalf("Adopt: %v", err)
	}

	if args := <-bound; args.Node != node || args.Tier != user.TierTrusted.String() {
		t.Fatalf("op bound node=%q tier=%q; want %q %q", args.Node, args.Tier, node, user.TierTrusted)
	}
	if got == nil || !objectID(t, got).IsEqual(objectID(t, membership)) {
		t.Fatalf("got %v; want the membership the member sent", got)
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
			got, err := clientSending(t, user.OpAdopt, tc.replies...).Adopt(astral.NewContext(nil), "node", user.TierMember)
			if got != nil {
				t.Fatalf("got %v; want no membership", got)
			}
			if !errors.Is(err, tc.want) && (err == nil || err.Error() != tc.want.Error()) {
				t.Fatalf("err = %v; want %v", err, tc.want)
			}
		})
	}
}
