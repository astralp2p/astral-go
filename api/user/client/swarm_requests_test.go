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

// clientSending returns a client whose op name sends replies, then closes the
// stream.
func clientSending(t *testing.T, name string, replies ...astral.Object) *Client {
	t.Helper()
	return clientForOp(t, name, func(_ *astral.Context, q *routing.IncomingQuery) error {
		ch := q.Accept()
		defer ch.Close()
		for _, o := range replies {
			if err := ch.Send(o); err != nil {
				return err
			}
		}
		return nil
	})
}

// listed is one call of the got func of SwarmRequests.
type listed struct {
	id      *astral.ObjectID
	status  user.RequestStatus
	request astral.Object
}

func listRequests(c *Client) ([]listed, error) {
	var got []listed
	err := c.SwarmRequests(astral.NewContext(nil), func(id *astral.ObjectID, status user.RequestStatus, request astral.Object) {
		got = append(got, listed{id, status, request})
	})
	return got, err
}

func joinRequest() *user.SignedJoinRequest {
	return &user.SignedJoinRequest{JoinRequest: &user.JoinRequest{
		Joiner:  astral.GenerateIdentity(),
		Carrier: astral.GenerateIdentity(),
		Powers:  []astral.String8{"manage_swarm"},
		FiledAt: astral.Time(time.Unix(1800000000, 0)),
		Timeout: astral.Time(time.Unix(1800003600, 0)),
	}}
}

// The client reads an entry ID, a status and a signed request for each
// request, until eos. A request of a kind this process does not know arrives
// unparsed rather than failing the list.
func TestSwarmRequestsClientReadsTriples(t *testing.T) {
	join := joinRequest()
	unknown := astral.NewUnparsedObject("test.unknown_request", []byte{1, 2, 3})
	idJoin, idUnknown := objectID(t, join), objectID(t, unknown)
	open, expired := user.RequestOpen, user.RequestExpired

	got, err := listRequests(clientSending(t, user.OpSwarmRequests,
		idJoin, &open, join,
		idUnknown, &expired, unknown,
		&astral.EOS{},
	))
	if err != nil {
		t.Fatalf("SwarmRequests: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("got %d requests; want 2", len(got))
	}
	if !got[0].id.IsEqual(idJoin) || got[0].status != open {
		t.Errorf("request 0 = %v %v; want %v %v", got[0].id, got[0].status, idJoin, open)
	}
	if r, ok := got[0].request.(*user.SignedJoinRequest); !ok || !r.Joiner.IsEqual(join.Joiner) {
		t.Errorf("request 0 = %#v; want the join request", got[0].request)
	}
	if !got[1].id.IsEqual(idUnknown) || got[1].status != expired {
		t.Errorf("request 1 = %v %v; want %v %v", got[1].id, got[1].status, idUnknown, expired)
	}
	if u, ok := got[1].request.(*astral.UnparsedObject); !ok || u.Type != unknown.Type {
		t.Errorf("request 1 = %#v; want the unparsed request", got[1].request)
	}
}

// A list cut short, a request cut inside its three objects, or objects out of
// their order fail the call, so a caller does not take a part for the whole
// or pair a status with the wrong request. A whole request read before the
// cut still reaches got. A refusal returns as the error.
func TestSwarmRequestsClientRejectsABrokenList(t *testing.T) {
	join := joinRequest()
	id := objectID(t, join)
	open := user.RequestOpen
	var unexpected *astral.ErrUnexpectedObject

	for _, tc := range []struct {
		name    string
		replies []astral.Object
		check   func(error) bool
		want    int
	}{
		{"no eos", []astral.Object{id, &open, join}, func(err error) bool { return errors.Is(err, io.ErrUnexpectedEOF) }, 1},
		{"eos after the status", []astral.Object{id, &open, &astral.EOS{}}, func(err error) bool { return errors.Is(err, io.ErrUnexpectedEOF) }, 0},
		{"status first", []astral.Object{&open, id, join, &astral.EOS{}}, func(err error) bool { return errors.As(err, &unexpected) }, 0},
		{"two IDs", []astral.Object{id, id, &open, join, &astral.EOS{}}, func(err error) bool { return errors.As(err, &unexpected) }, 0},
		{"no status", []astral.Object{id, join, &astral.EOS{}}, func(err error) bool { return errors.As(err, &unexpected) }, 0},
		{"refusal", []astral.Object{auth.ErrNotPermitted}, func(err error) bool { return err != nil && err.Error() == auth.ErrNotPermitted.Error() }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := listRequests(clientSending(t, user.OpSwarmRequests, tc.replies...))
			if !tc.check(err) {
				t.Fatalf("err = %v", err)
			}
			if len(got) != tc.want {
				t.Fatalf("got %d requests; want %d", len(got), tc.want)
			}
		})
	}
}
