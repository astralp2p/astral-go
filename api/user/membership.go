package user

import (
	"errors"
	"io"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// A Membership is an auth.Contract that carries exactly one permit, for
// MemberAction (see IsMembership). There is no separate membership wire type:
// SwarmState stores it as an auth.SignedContract. What a member may do beyond
// membership comes from its management contracts, not from the Membership.

// MemberAction is the Membership permit. It names itself "member" in a
// contract's signable text (auth.PermitWorder), so a Coldcard shows it.
type MemberAction struct{ auth.Action }

func (MemberAction) ObjectType() string { return "mod.user.member_action" }

func (MemberAction) PermitWord() string { return "member" }

// MemberAction carries no field beyond auth.Action and evaluates no
// constraints, so a member permit with constraints is refused (see
// SeeSwarmAction).

func (a MemberAction) WriteTo(w io.Writer) (int64, error)      { return astral.Objectify(&a).WriteTo(w) }
func (a *MemberAction) ReadFrom(r io.Reader) (int64, error)    { return astral.Objectify(a).ReadFrom(r) }
func (a MemberAction) ApplyConstraints(cs *astral.Bundle) bool { return noConstraints(cs) }

func noConstraints(cs *astral.Bundle) bool { return cs == nil || len(cs.Objects()) == 0 }

// NewMembership builds the Membership by which issuer, the user or a node
// holding ManageSwarmAction, admits subject. requestID is the entry ID of the
// stored request the membership answers (auth.Contract.RequestID): for a
// membership a carrier signs in the carrier session, the entry ID of the
// SignedJoinRequest the carrier filed, also when the user key issues it in a
// ceremony during that join. It is nil only when the membership answers no
// request, e.g. one the user key signs directly outside a join. The contract
// carries one member permit, Delegation 0, no constraints, and expires after
// duration. It counts only once both issuer and subject have signed it.
//
// NewMembership reads the clock, so two calls never build the same body. A
// membership signed in the carrier session must have the same body each time
// a join resumes with the same request; it is built with NewMembershipUntil
// and JoinMembershipExpiry instead.
func NewMembership(issuer, subject *astral.Identity, requestID *astral.ObjectID, duration time.Duration) (*auth.Contract, error) {
	if duration <= 0 {
		return nil, errors.New("membership: duration must be positive")
	}
	return NewMembershipUntil(issuer, subject, requestID, astral.Time(time.Now().Add(duration)))
}

// NewMembershipUntil is NewMembership with an explicit expiry: the contract
// expires at expiresAt, which must be set. It reads no clock, so the same
// arguments always build the same body; whether expiresAt lies in the future
// is the caller's to check.
func NewMembershipUntil(issuer, subject *astral.Identity, requestID *astral.ObjectID, expiresAt astral.Time) (*auth.Contract, error) {
	switch {
	case issuer.IsZero() || subject.IsZero():
		return nil, errors.New("membership: issuer and subject are required")
	case expiresAt.Time().IsZero():
		return nil, errors.New("membership: expiry is required")
	}

	return &auth.Contract{
		Issuer:    issuer,
		Subject:   subject,
		Permits:   []*auth.Permit{{Action: astral.String8(MemberAction{}.ObjectType())}},
		ExpiresAt: expiresAt,
		RequestID: requestID,
	}, nil
}

// JoinMembershipExpiry returns the expiry of the membership that answers req
// in the carrier session: req.FiledAt plus validity, but no later than
// issuerExpiry. A zero issuerExpiry sets no bound; it is passed when the user
// key issues the membership, since the user key holds no membership. When a
// node issues it, issuerExpiry is the earlier ExpiresAt of that node's
// Membership and its ManageSwarmAction contract. The result is a function of
// its arguments alone, never of the time of signing, so a join that resumes
// with the same signed request after a dropped connection receives a
// membership with the same body, as long as the issuer's contracts are the
// same.
//
// FiledAt is the carrier's claim: checking that req is not filed in the future
// is the caller's, and issuerExpiry caps what a carrier gains by a later
// FiledAt in any case.
func JoinMembershipExpiry(req *JoinRequest, validity time.Duration, issuerExpiry astral.Time) astral.Time {
	if req == nil {
		return astral.Time{}
	}
	expires := req.FiledAt.Time().Add(validity)
	if bound := issuerExpiry.Time(); !bound.IsZero() && bound.Before(expires) {
		expires = bound
	}
	return astral.Time(expires)
}

// IsMembership reports whether c is a Membership: exactly one permit, for
// MemberAction, with Delegation 0 and no constraints, as NewMembership builds
// it. Any other permit makes c no Membership. It checks no signature, expiry
// or expulsion; a Membership counts only with a valid IssuerSig and
// SubjectSig.
func IsMembership(c *auth.Contract) bool {
	if c == nil || len(c.Permits) != 1 || c.Permits[0] == nil {
		return false
	}
	p := c.Permits[0]
	return string(p.Action) == MemberAction{}.ObjectType() && p.Delegation == 0 && noConstraints(p.Constraints)
}

func init() { astral.MustAdd(&MemberAction{}) }
