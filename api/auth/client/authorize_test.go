package auth

import (
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/query"
	"github.com/astralp2p/astral-go/lib/routing"
)

// localRouter routes queries in-process, so the real client talks to the real op over a pipe.
type localRouter struct {
	inner astral.Router
	id    *astral.Identity
}

func (r *localRouter) RouteQuery(ctx *astral.Context, q *astral.InFlightQuery) (astral.Conn, error) {
	return query.RouteInFlight(ctx, r.inner, q)
}

func (r *localRouter) GuestID() *astral.Identity { return r.id }
func (r *localRouter) HostID() *astral.Identity  { return r.id }

// TestAuthorize: the op receives the action, and the client tells a refusal from a question that got no answer.
func TestAuthorize(t *testing.T) {
	actor := astral.GenerateIdentity()

	for _, tc := range []struct {
		name   string
		answer astral.Object
		allow  bool
		failed bool
	}{
		{"ack", &astral.Ack{}, true, false},
		{"not permitted", auth.ErrNotPermitted, false, false},
		{"another error", astral.NewError("not an action"), false, true},
		{"another object", astral.NewString8("yes"), false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asked := make(chan astral.Object, 1)
			op, err := routing.NewOp(func(_ *astral.Context, q *routing.IncomingQuery) error {
				ch := q.Accept()
				defer ch.Close()
				o, err := ch.Receive()
				if err != nil {
					return err
				}
				asked <- o
				return ch.Send(tc.answer)
			})
			if err != nil {
				t.Fatal(err)
			}
			ops := routing.NewOpRouter()
			if err = ops.AddOp(auth.MethodAuthorize, op); err != nil {
				t.Fatal(err)
			}
			id := astral.GenerateIdentity()
			c := New(id, astrald.New(&localRouter{inner: ops, id: id}))

			allow, err := c.Authorize(astral.NewContext(nil), &auth.UseGatewayAction{Check: auth.NewCheck(actor)})
			if allow != tc.allow || (err != nil) != tc.failed {
				t.Fatalf("Authorize = %v, %v; want %v, failed %v", allow, err, tc.allow, tc.failed)
			}
			if a, ok := (<-asked).(*auth.UseGatewayAction); !ok || !a.Actor().IsEqual(actor) {
				t.Fatalf("the op received %v", a)
			}
		})
	}
}
