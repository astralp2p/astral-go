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

// A Membership is an auth.Contract that carries the swarm_member_role clause (see IsMembership), and the highest
// role its powers grant (see NewMembership). SwarmState stores it as an auth.SignedContract.

// MemberAction is the former membership permit. A Membership no longer carries it.
type MemberAction struct{ auth.Action }

func (MemberAction) ObjectType() string { return "mod.user.member_action" }

func (MemberAction) PermitWord() string { return "member" }

func (a MemberAction) WriteTo(w io.Writer) (int64, error)      { return astral.Objectify(&a).WriteTo(w) }
func (a *MemberAction) ReadFrom(r io.Reader) (int64, error)    { return astral.Objectify(a).ReadFrom(r) }
func (a MemberAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// todo: drop the management action types once no astrald branch passes them.
var managementRoles = map[string]string{
	ManageSwarmAction{}.ObjectType():    SwarmManagerRole{}.ObjectType(),
	ManageUserDataAction{}.ObjectType(): SwarmTrustedMemberRole{}.ObjectType(),
}

// NewMembership builds the Membership by which issuer admits subject until expiresAt, which must be set. requestID
// is the entry ID of the stored request it answers, nil for none. roles are the power roles granted
// (swarm_manager_role, swarm_trusted_member_role), none twice. The contract carries swarm_member_role and the
// highest of roles, each at Delegation 0 and without constraints.
//
// note: it reads no clock, so a join that resumes with the same request builds the same body.
func NewMembership(issuer, subject *astral.Identity, requestID *astral.ObjectID, expiresAt astral.Time, roles ...string) (*auth.Contract, error) {
	switch {
	case issuer.IsZero() || subject.IsZero():
		return nil, errors.New("membership: issuer and subject are required")
	case expiresAt.Time().IsZero():
		return nil, errors.New("membership: expiry is required")
	}

	granted := make([]string, len(roles))
	for i, role := range roles {
		if r, ok := managementRoles[role]; ok {
			role = r
		}
		if !slices.Contains(powerRoles, role) || slices.Contains(granted[:i], role) {
			return nil, fmt.Errorf("membership: %q is not a power role, or is named twice", roles[i])
		}
		granted[i] = role
	}

	clauses := []*auth.Clause{{Type: astral.String8(SwarmMemberRole{}.ObjectType())}}
	if i := slices.IndexFunc(powerRoles, func(r string) bool { return slices.Contains(granted, r) }); i >= 0 {
		clauses = append(clauses, &auth.Clause{Type: astral.String8(powerRoles[i])})
	}

	return &auth.Contract{
		Issuer:    issuer,
		Subject:   subject,
		Clauses:   clauses,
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

// IsMembership reports whether c carries the swarm_member_role clause. It checks no signature, expiry or expulsion.
func IsMembership(c *auth.Contract) bool {
	if c == nil {
		return false
	}
	return slices.ContainsFunc(c.Clauses, func(p *auth.Clause) bool {
		return p != nil && string(p.Type) == SwarmMemberRole{}.ObjectType()
	})
}

func init() { astral.MustAdd(&MemberAction{}) }
