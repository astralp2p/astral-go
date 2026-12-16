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

// answerArgs mirrors the arguments control-plane sends user.answer_request:
// the entry ID, the word approve or decline, and who signs.
type answerArgs struct {
	ID     *astral.ObjectID `query:"required"`
	Answer string           `query:"required"`
	As     string
}

// The client names the request by its entry ID, the answer by its word and,
// when given, the signer, and returns the signed answer the target sends.
func TestAnswerRequestClientArgs(t *testing.T) {
	request := objectID(t, joinRequest())

	for _, tc := range []struct {
		approve bool
		as      string
	}{{true, ""}, {false, ""}, {true, "user"}, {false, "user"}} {
		approve, as := tc.approve, tc.as
		t.Run(fmt.Sprintf("approve=%v/as=%q", approve, as), func(t *testing.T) {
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

			answer, err := c.AnswerRequest(astral.NewContext(nil), request, approve, as)
			if err != nil {
				t.Fatalf("AnswerRequest: %v", err)
			}

			args := <-bound
			want := map[bool]string{true: "approve", false: "decline"}[approve]
			if !args.ID.IsEqual(request) || args.Answer != want || args.As != as {
				t.Fatalf("op bound id=%v answer=%q as=%q; want %v %q %q", args.ID, args.Answer, args.As, request, want, as)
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

// A refusal returns as the error, and an answer that ends with nothing
// written is an unexpected end, not a nil answer with a nil error.
func TestAnswerRequestClientReturnsTheRefusal(t *testing.T) {
	request := objectID(t, joinRequest())

	_, err := clientSending(t, user.OpAnswerRequest, auth.ErrNotPermitted).AnswerRequest(astral.NewContext(nil), request, true, "")
	if err == nil || err.Error() != auth.ErrNotPermitted.Error() {
		t.Fatalf("err = %v; want %q", err, auth.ErrNotPermitted)
	}

	answer, err := clientSending(t, user.OpAnswerRequest).AnswerRequest(astral.NewContext(nil), request, false, "")
	if answer != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, %v; want nil, %v", answer, err, io.ErrUnexpectedEOF)
	}
}
