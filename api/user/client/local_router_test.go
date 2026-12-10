package user

import (
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/query"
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

// relayContract returns a signed contract issued by issuer, a stand-in for a
// membership. n marks its signatures, so two contracts differ.
func relayContract(issuer *astral.Identity, n byte) *auth.SignedContract {
	return &auth.SignedContract{
		Contract: &auth.Contract{
			Issuer:    issuer,
			Subject:   astral.GenerateIdentity(),
			Permits:   []*auth.Permit{{Action: "mod.nodes.relay_for_action"}},
			ExpiresAt: astral.Time(time.Unix(1800000000, 0)),
		},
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
