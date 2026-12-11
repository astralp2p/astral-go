package user

import (
	"errors"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
)

// singleObjectCall calls one op that answers with a single object, and
// reports whether the call returned an answer.
type singleObjectCall func(c *Client, ctx *astral.Context) (answered bool, err error)

// singleObjectCalls are the calls that read one answer object, other than
// Join, Adopt and AnswerRequest, which their own tests cover. Bootstrap and
// DeriveIdentity ask the node to generate the words, so the call sends
// nothing on the stream the node cuts.
var singleObjectCalls = map[string]struct {
	op   string
	call singleObjectCall
}{
	"Contract": {user.OpContract, func(c *Client, ctx *astral.Context) (bool, error) {
		got, err := c.Contract(ctx)
		return got != nil, err
	}},
	"Expel": {user.OpExpel, func(c *Client, ctx *astral.Context) (bool, error) {
		got, err := c.Expel(ctx, astral.GenerateIdentity())
		return got != nil, err
	}},
	"Info": {user.OpInfo, func(c *Client, ctx *astral.Context) (bool, error) {
		got, err := c.Info(ctx)
		return got != nil, err
	}},
	"Bootstrap": {user.OpBootstrap, func(c *Client, ctx *astral.Context) (bool, error) {
		got, err := c.Bootstrap(ctx, "", "")
		return got != nil, err
	}},
	"DeriveIdentity": {user.OpDeriveIdentity, func(c *Client, ctx *astral.Context) (bool, error) {
		got, err := c.DeriveIdentity(ctx, "", "")
		return got != nil, err
	}},
}

// A refusal returns as the error, and a stream cut before the answer is an
// unexpected end, not a nil answer with a nil error.
func TestSingleObjectCallsEnd(t *testing.T) {
	ends := []struct {
		name    string
		replies []astral.Object
		want    error
	}{
		{"refusal", []astral.Object{user.ErrNoActiveContract}, user.ErrNoActiveContract},
		{"cut", nil, io.ErrUnexpectedEOF},
	}

	for name, tc := range singleObjectCalls {
		for _, end := range ends {
			t.Run(name+"/"+end.name, func(t *testing.T) {
				answered, err := tc.call(clientSending(t, tc.op, end.replies...), astral.NewContext(nil))
				if answered {
					t.Fatal("got an answer; want none")
				}
				if !errors.Is(err, end.want) && (err == nil || err.Error() != end.want.Error()) {
					t.Fatalf("err = %v; want %v", err, end.want)
				}
			})
		}
	}
}
