package user

import (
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
// at tier. The contract carries one non-delegable permit, the tier's action,
// and expires after duration. An invalid tier yields a permit with an empty
// action, which ContractTier does not recognise.
func NewMembership(issuer, subject *astral.Identity, tier Tier, duration time.Duration) *auth.Contract {
	return &auth.Contract{
		Issuer:    issuer,
		Subject:   subject,
		Permits:   []*auth.Permit{{Action: astral.String8(tier.Action())}},
		ExpiresAt: astral.Time(time.Now().Add(duration)),
	}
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
