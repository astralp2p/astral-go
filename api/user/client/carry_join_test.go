package user

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/routing"
)

// carryArgs mirrors the argument user.carry_join takes: the powers the caller
// asks for, a comma list.
type carryArgs struct {
	Powers string
}

// The carrier sends its membership, the request and the proposal, reads the
// joiner's signature, then streams an answer and the joiner's membership
// before its eos. got sees every object in order, its reply to the proposal
// reaches the carrier, and the call ends with nil.
//
// The proposal stands in for a type this process has no blueprint for, so it
// also proves that one reaches got unparsed.
func TestCarryJoinClientStreamsProgress(t *testing.T) {
	carrierMembership := signedMembership(t, astral.GenerateIdentity(), 1)
	request := joinRequest()
	proposal := astral.NewUnparsedObject("test.proposal", []byte{1, 2, 3})
	decline := &user.SignedDecline{Decline: user.NewDecline(astral.GenerateIdentity(), objectID(t, request))}
	membership := signedMembership(t, astral.GenerateIdentity(), 2)
	signature := &crypto.Signature{Scheme: "asn1", Data: []byte{9}}

	bound := make(chan carryArgs, 1)
	signed := make(chan *crypto.Signature, 1)
	c := clientForOp(t, user.OpCarryJoin, func(_ *astral.Context, q *routing.IncomingQuery, args carryArgs) error {
		bound <- args
		ch := q.Accept()
		defer ch.Close()

		for _, o := range []astral.Object{carrierMembership, request, proposal} {
			if err := ch.Send(o); err != nil {
				return err
			}
		}
		var sig *crypto.Signature
		if err := ch.Switch(channel.Expect(&sig), channel.FailOnEOF()); err != nil {
			return err
		}
		signed <- sig
		for _, o := range []astral.Object{decline, membership, &astral.EOS{}} {
			if err := ch.Send(o); err != nil {
				return err
			}
		}
		return nil
	})

	// why: a client that does not send the reply leaves both sides waiting.
	ctx, cancel := astral.NewContext(nil).WithTimeout(5 * time.Second)
	defer cancel()

	var got []string
	err := c.CarryJoin(ctx, []string{"manage_swarm", "manage_user_data"}, func(obj astral.Object) (astral.Object, error) {
		got = append(got, obj.ObjectType())
		if obj.ObjectType() == proposal.Type {
			return signature, nil
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("CarryJoin: %v", err)
	}

	if args := <-bound; args.Powers != "manage_swarm,manage_user_data" {
		t.Fatalf("op bound powers %q; want %q", args.Powers, "manage_swarm,manage_user_data")
	}
	if sig := <-signed; sig.Scheme != signature.Scheme || string(sig.Data) != string(signature.Data) {
		t.Fatalf("carrier read %+v; want the joiner's signature", sig)
	}
	want := []string{
		carrierMembership.ObjectType(), request.ObjectType(), proposal.Type,
		decline.ObjectType(), membership.ObjectType(),
	}
	if len(got) != len(want) {
		t.Fatalf("got %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("object %d is %v; want %v", i, got[i], want[i])
		}
	}
}

// The call returns an end the carrier sends, an error got returns, and an
// unexpected end for a stream cut before its eos.
func TestCarryJoinClientEnds(t *testing.T) {
	expired := astral.NewError("join request expired")
	stop := errors.New("proposal names another swarm")
	request := joinRequest()

	for _, tc := range []struct {
		name    string
		replies []astral.Object
		got     func(astral.Object) (astral.Object, error)
		want    error
	}{
		{"carrier ends", []astral.Object{request, expired}, nil, expired},
		{"got ends", []astral.Object{request, &astral.EOS{}}, func(astral.Object) (astral.Object, error) { return nil, stop }, stop},
		{"cut", []astral.Object{request}, nil, io.ErrUnexpectedEOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.got
			if got == nil {
				got = func(astral.Object) (astral.Object, error) { return nil, nil }
			}
			err := clientSending(t, user.OpCarryJoin, tc.replies...).CarryJoin(astral.NewContext(nil), nil, got)
			if !errors.Is(err, tc.want) && (err == nil || err.Error() != tc.want.Error()) {
				t.Fatalf("err = %v; want %v", err, tc.want)
			}
		})
	}
}
