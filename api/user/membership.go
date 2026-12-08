package user

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// A membership is an auth.Contract that carries exactly one tier permit. There
// is no separate membership wire type. It sits next to the node contract
// (NewNodeContract), which it does not replace.

// MemberAction, TrustedAction and PrivilegedMemberAction are the tier permits.
// They carry no fields beyond auth.Action and evaluate no constraints, so a tier
// permit with constraints is refused (see SeeSwarmAction).
type MemberAction struct{ auth.Action }
type TrustedAction struct{ auth.Action }
type PrivilegedMemberAction struct{ auth.Action }

func (MemberAction) ObjectType() string           { return "mod.user.member_action" }
func (TrustedAction) ObjectType() string          { return "mod.user.trusted_action" }
func (PrivilegedMemberAction) ObjectType() string { return "mod.user.privileged_member_action" }

func (a MemberAction) WriteTo(w io.Writer) (int64, error)      { return astral.Objectify(&a).WriteTo(w) }
func (a *MemberAction) ReadFrom(r io.Reader) (int64, error)    { return astral.Objectify(a).ReadFrom(r) }
func (a MemberAction) ApplyConstraints(cs *astral.Bundle) bool { return noConstraints(cs) }

func (a TrustedAction) WriteTo(w io.Writer) (int64, error)      { return astral.Objectify(&a).WriteTo(w) }
func (a *TrustedAction) ReadFrom(r io.Reader) (int64, error)    { return astral.Objectify(a).ReadFrom(r) }
func (a TrustedAction) ApplyConstraints(cs *astral.Bundle) bool { return noConstraints(cs) }

func (a PrivilegedMemberAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *PrivilegedMemberAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a PrivilegedMemberAction) ApplyConstraints(cs *astral.Bundle) bool { return noConstraints(cs) }

func noConstraints(cs *astral.Bundle) bool { return cs == nil || len(cs.Objects()) == 0 }

// NewMembership builds the membership contract by which issuer admits subject
// at tier. requestID is the entry ID of the stored request the membership
// answers (auth.Contract.RequestID), or nil when it answers no request. The
// contract carries one non-delegable tier permit and expires after duration.
// It refuses a zero issuer or subject, an invalid tier and a duration that is
// not positive, as astral-go main does.
func NewMembership(issuer, subject *astral.Identity, tier Tier, requestID *astral.ObjectID, duration time.Duration) (*auth.Contract, error) {
	switch {
	case issuer.IsZero() || subject.IsZero():
		return nil, errors.New("membership: issuer and subject are required")
	case !tier.IsValid():
		return nil, fmt.Errorf("membership: invalid tier %q", string(tier))
	case duration <= 0:
		return nil, errors.New("membership: duration must be positive")
	}

	return &auth.Contract{
		Issuer:    issuer,
		Subject:   subject,
		Permits:   []*auth.Permit{{Action: astral.String8(tier.Action())}},
		ExpiresAt: astral.Time(time.Now().Add(duration)),
		RequestID: requestID,
	}, nil
}

// ContractTier returns the tier a contract grants. It returns false unless the
// contract carries exactly one tier permit.
func ContractTier(c *auth.Contract) (Tier, bool) {
	if c == nil {
		return "", false
	}
	var found Tier
	for _, p := range c.Permits {
		if p == nil {
			continue
		}
		for _, t := range Tiers {
			if string(p.Action) != t.Action() {
				continue
			}
			if found != "" {
				return "", false
			}
			found = t
		}
	}
	return found, found != ""
}

func init() {
	astral.MustAdd(&MemberAction{}, &TrustedAction{}, &PrivilegedMemberAction{})
}
