package user

import (
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/routing"
)

// answerArgs mirrors the arguments user.answer_request takes: the entry ID,
// the word approve or decline, and the optional signer.
type answerArgs struct {
	ID     *astral.ObjectID `query:"required"`
	Answer string           `query:"required"`
	As     string
}

// The client names the request by its entry ID and the answer by its word,
// and returns the signed answer the target sends.
func TestAnswerRequestClientArgs(t *testing.T) {
	request := objectID(t, joinRequest())

	for _, approve := range []bool{true, false} {
		t.Run(fmt.Sprint("approve=", approve), func(t *testing.T) {
			bound := make(chan answerArgs, 1)
			c := clientForOp(t, user.OpAnswerRequest, func(_ *astral.Context, q *routing.IncomingQuery, args answerArgs) error {
				bound <- args
				ch := q.Accept()
				defer ch.Close()
				if args.Answer == "approve" {
					return ch.Send(&user.SignedApproval{Approval: user.NewApproval(astral.GenerateIdentity(), args.ID)})
				}
				return ch.Send(&user.SignedDecline{Decline: user.NewDecline(astral.GenerateIdentity(), args.ID)})
			})

			answer, err := c.AnswerRequest(astral.NewContext(nil), request, approve)
			if err != nil {
				t.Fatalf("AnswerRequest: %v", err)
			}

			args := <-bound
			want := map[bool]string{true: "approve", false: "decline"}[approve]
			if !args.ID.IsEqual(request) || args.Answer != want {
				t.Fatalf("op bound id=%v answer=%q; want %v %q", args.ID, args.Answer, request, want)
			}
			switch a := answer.(type) {
			case *user.SignedApproval:
				if !approve || !a.RequestID.IsEqual(request) {
					t.Fatalf("got an approval of %v for approve=%v", a.RequestID, approve)
				}
			case *user.SignedDecline:
				if approve || !a.RequestID.IsEqual(request) {
					t.Fatalf("got a decline of %v for approve=%v", a.RequestID, approve)
				}
			default:
				t.Fatalf("got %#v; want the signed answer", answer)
			}
		})
	}
}

// AnswerRequestAs sends the signer it names as the as argument, and an empty
// signer sends no as at all, as AnswerRequest does, so the target picks the
// kind's own signer.
func TestAnswerRequestAsSendsTheSigner(t *testing.T) {
	request := objectID(t, joinRequest())

	for _, tc := range []struct {
		name string
		call func(*Client) (astral.Object, error)
		want string // "" when no as is sent
	}{
		{"AnswerRequest", func(c *Client) (astral.Object, error) {
			return c.AnswerRequest(astral.NewContext(nil), request, true)
		}, ""},
		{"empty", func(c *Client) (astral.Object, error) {
			return c.AnswerRequestAs(astral.NewContext(nil), request, true, "")
		}, ""},
		{"node", func(c *Client) (astral.Object, error) {
			return c.AnswerRequestAs(astral.NewContext(nil), request, true, user.AnswerAsNode)
		}, "node"},
		{"user", func(c *Client) (astral.Object, error) {
			return c.AnswerRequestAs(astral.NewContext(nil), request, false, user.AnswerAsUser)
		}, "user"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bound := make(chan answerArgs, 1)
			sent := make(chan map[string]string, 1)
			c := clientForOp(t, user.OpAnswerRequest, func(_ *astral.Context, q *routing.IncomingQuery, args answerArgs) error {
				bound <- args
				sent <- sentArgs(q)
				ch := q.Accept()
				defer ch.Close()
				return ch.Send(&user.SignedDecline{Decline: user.NewDecline(astral.GenerateIdentity(), args.ID)})
			})

			if _, err := tc.call(c); err != nil {
				t.Fatalf("call: %v", err)
			}

			if args := <-bound; args.As != tc.want || !args.ID.IsEqual(request) {
				t.Fatalf("op bound id=%v as=%q; want %v %q", args.ID, args.As, request, tc.want)
			}
			want := 2 // id and answer
			if tc.want != "" {
				want = 3
			}
			if args := <-sent; args["as"] != tc.want || len(args) != want {
				t.Fatalf("client sent %v; want as=%q", args, tc.want)
			}
		})
	}
}

// A refusal returns as the error, and an answer that ends with nothing
// written is an unexpected end, not a nil answer with a nil error.
func TestAnswerRequestClientReturnsTheRefusal(t *testing.T) {
	request := objectID(t, joinRequest())

	_, err := clientSending(t, user.OpAnswerRequest, auth.ErrNotPermitted).AnswerRequest(astral.NewContext(nil), request, true)
	if err == nil || err.Error() != auth.ErrNotPermitted.Error() {
		t.Fatalf("err = %v; want %q", err, auth.ErrNotPermitted)
	}

	answer, err := clientSending(t, user.OpAnswerRequest).AnswerRequest(astral.NewContext(nil), request, false)
	if answer != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, %v; want nil, %v", answer, err, io.ErrUnexpectedEOF)
	}
}
