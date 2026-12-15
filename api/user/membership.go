package user

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// A Membership is an auth.Contract that carries the member permit, for
// MemberAction (see IsMembership), and one permit per power the member holds
// (see NewMembership). There is no separate membership wire type: SwarmState
// stores it as an auth.SignedContract. It has one expiry, which every power
// shares.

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

// NewMembership builds the Membership by which issuer, the user, admits
// subject. requestID is the entry ID of the stored request the membership
// answers (auth.Contract.RequestID): for a membership a carrier signs in the
// carrier session, the entry ID of the SignedJoinRequest the carrier filed,
// also when the user key issues it in a ceremony during that join. It is nil
// only when the membership answers no request, e.g. one the user key signs
// directly outside a join. The contract carries the member permit, then one
// permit for each of actions, which must be management actions (see
// ManagementActions), none twice. It has Delegation 0 and no constraints, and
// expires at expiresAt, which must be set. It counts only once both issuer and
// subject have signed it.
//
// NewMembership reads no clock, so the same arguments always build the same
// body, as a membership signed in the carrier session needs when a join
// resumes with the same request (see JoinMembershipExpiry). Whether expiresAt
// lies in the future is the caller's to check.
func NewMembership(issuer, subject *astral.Identity, requestID *astral.ObjectID, expiresAt astral.Time, actions ...string) (*auth.Contract, error) {
	switch {
	case issuer.IsZero() || subject.IsZero():
		return nil, errors.New("membership: issuer and subject are required")
	case expiresAt.Time().IsZero():
		return nil, errors.New("membership: expiry is required")
	}

	permits := []*auth.Permit{{Action: astral.String8(MemberAction{}.ObjectType())}}
	for i, action := range actions {
		if !slices.Contains(ManagementActions, action) || slices.Contains(actions[:i], action) {
			return nil, fmt.Errorf("membership: %q is not a management action, or is named twice", action)
		}
		permits = append(permits, &auth.Permit{Action: astral.String8(action)})
	}

	return &auth.Contract{
		Issuer:    issuer,
		Subject:   subject,
		Permits:   permits,
		ExpiresAt: expiresAt,
		RequestID: requestID,
	}, nil
}

// JoinMembershipExpiry returns the expiry of the membership that answers req
// in the carrier session: req.FiledAt plus validity, but no later than
// issuerExpiry, the expiry of the issuer's own membership. A zero issuerExpiry
// sets no bound; it is passed when the user key issues the membership, since
// the user key holds no membership. The result is a function of its arguments
// alone, never of the time of signing, so a join that resumes with the same
// signed request after a dropped connection receives a membership with the
// same body, as long as the issuer's membership is the same.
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

// IsMembership reports whether c is a Membership: it carries the member
// permit. Other permits, such as the power permits, do not matter. It checks
// no signature, expiry or expulsion; a Membership counts only with a valid
// IssuerSig and SubjectSig.
func IsMembership(c *auth.Contract) bool {
	if c == nil {
		return false
	}
	return slices.ContainsFunc(c.Permits, func(p *auth.Permit) bool {
		return p != nil && string(p.Action) == MemberAction{}.ObjectType()
	})
}

func init() { astral.MustAdd(&MemberAction{}) }
