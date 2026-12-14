package user

import (
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/query"
	"github.com/astralp2p/astral-go/lib/routing"
)

// localRouter routes queries in-process, so the real client talks to the real op
// over a pipe with no node involved.
type localRouter struct {
	inner astral.Router
	id    *astral.Identity
}

func (r *localRouter) RouteQuery(ctx *astral.Context, q *astral.InFlightQuery) (astral.Conn, error) {
	return query.RouteInFlight(ctx, r.inner, q)
}

func (r *localRouter) GuestID() *astral.Identity { return r.id }
func (r *localRouter) HostID() *astral.Identity  { return r.id }

// sentArgs returns the arguments the client put in q's query string, every
// key the client sent whether or not the op declares it.
func sentArgs(q *routing.IncomingQuery) map[string]string {
	_, args := query.Parse(q.QueryString())
	return args
}

// signedMembership returns a membership that issuer signed for a
// fresh subject, a stand-in for the membership a carrier or a joiner holds. n
// marks its signatures, so two memberships differ.
func signedMembership(t *testing.T, issuer *astral.Identity, n byte) *auth.SignedContract {
	t.Helper()
	contract, err := user.NewMembershipUntil(issuer, astral.GenerateIdentity(), nil, astral.Time(time.Unix(1800000000, 0)))
	if err != nil {
		t.Fatal(err)
	}
	return &auth.SignedContract{
		Contract:   contract,
		IssuerSig:  &crypto.Signature{Scheme: "asn1", Data: []byte{n}},
		SubjectSig: &crypto.Signature{Scheme: "asn1", Data: []byte{n}},
	}
}

func objectID(t *testing.T, o astral.Object) *astral.ObjectID {
	t.Helper()
	id, err := astral.ResolveObjectID(o)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
