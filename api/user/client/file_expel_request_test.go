package user

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/routing"
)

// expelArgs mirrors the argument user.file_expel_request takes.
type expelArgs struct {
	Identity string `query:"required"`
}

func signedExpulsion(subject *astral.Identity, request *astral.ObjectID) *user.SignedExpulsion {
	return &user.SignedExpulsion{
		Expulsion: &user.Expulsion{
			Issuer:     astral.GenerateIdentity(),
			Subject:    subject,
			ExpelledAt: astral.Time(time.Unix(1800000000, 0)),
			RequestID:  request,
		},
		IssuerSig: &crypto.Signature{Scheme: "asn1", Data: []byte{1}},
	}
}

// The client names the node to expel under the op's required argument. The
// target sends the request's entry ID, an answer and the ban before its eos,
// and got sees each in order.
//
// The unknown answer stands in for a type this process has no blueprint for,
// so it also proves that one reaches got unparsed.
func TestFileExpelRequestSendsIdentityAndReadsIDAnswersBan(t *testing.T) {
	subject := astral.GenerateIdentity()
	request := objectID(t, astral.NewString8("expel request"))
	approval := &user.SignedApproval{Approval: user.NewApproval(astral.GenerateIdentity(), request)}
	unknown := astral.NewUnparsedObject("test.answer", []byte{1, 2, 3})
	ban := signedExpulsion(subject, request)

	bound := make(chan string, 1)
	c := clientForOp(t, user.OpFileExpelRequest, func(_ *astral.Context, q *routing.IncomingQuery, args expelArgs) error {
		bound <- args.Identity
		ch := q.Accept()
		defer ch.Close()

		for _, o := range []astral.Object{request, approval, unknown, ban, &astral.EOS{}} {
			if err := ch.Send(o); err != nil {
				return err
			}
		}
		return nil
	})

	var got []astral.Object
	err := c.FileExpelRequest(astral.NewContext(nil), subject, func(obj astral.Object) error {
		got = append(got, obj)
		return nil
	})
	if err != nil {
		t.Fatalf("FileExpelRequest: %v", err)
	}

	if id := <-bound; id != subject.String() {
		t.Fatalf("op bound identity %q; want %q", id, subject)
	}
	if len(got) != 4 {
		t.Fatalf("got %d objects; want 4", len(got))
	}
	if id, ok := got[0].(*astral.ObjectID); !ok || !id.IsEqual(request) {
		t.Fatalf("first object is %v; want the request ID %v", got[0], request)
	}
	if a, ok := got[1].(*user.SignedApproval); !ok || !a.RequestID.IsEqual(request) {
		t.Fatalf("second object is %v; want the approval of the request", got[1])
	}
	if u, ok := got[2].(*astral.UnparsedObject); !ok || u.Type != unknown.Type {
		t.Fatalf("third object is %v; want the unparsed answer", got[2])
	}
	if b, ok := got[3].(*user.SignedExpulsion); !ok || !b.Subject.IsEqual(subject) || !b.RequestID.IsEqual(request) {
		t.Fatalf("last object is %v; want the ban of %v that answers the request", got[3], subject)
	}
}

// The call returns an end the target sends, an error got returns, and an
// unexpected end for a stream cut before its eos.
func TestFileExpelRequestEnds(t *testing.T) {
	expired := astral.NewError("request expired")
	stop := errors.New("not the request I filed")
	request := objectID(t, astral.NewString8("expel request"))

	for _, tc := range []struct {
		name    string
		replies []astral.Object
		got     func(astral.Object) error
		want    error
	}{
		{"target ends", []astral.Object{request, expired}, nil, expired},
		{"got ends", []astral.Object{request, &astral.EOS{}}, func(astral.Object) error { return stop }, stop},
		{"cut", []astral.Object{request}, nil, io.ErrUnexpectedEOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.got
			if got == nil {
				got = func(astral.Object) error { return nil }
			}
			err := clientSending(t, user.OpFileExpelRequest, tc.replies...).FileExpelRequest(astral.NewContext(nil), astral.GenerateIdentity(), got)
			if !errors.Is(err, tc.want) && (err == nil || err.Error() != tc.want.Error()) {
				t.Fatalf("err = %v; want %v", err, tc.want)
			}
		})
	}
}
