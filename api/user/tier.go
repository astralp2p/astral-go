package user

import (
	"encoding/json"
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// Tier is a swarm member's tier. A membership contract carries it as one permit
// (see NewMembership). Only the user adds nodes, at every tier. The wire carries
// the word itself, so JSON shows it as written here, and a membership's
// signable text names the tier by this word (see MemberAction). The zero value
// "" is never valid.
type Tier astral.String8

const (
	TierMember           Tier = "member"            // connectivity and swarm sync
	TierTrusted          Tier = "trusted"           // sees files
	TierPrivilegedMember Tier = "privileged_member" // acts for the user except adding and expelling nodes
)

// Tiers lists every valid Tier, lowest first.
var Tiers = []Tier{TierMember, TierTrusted, TierPrivilegedMember}

// IsValid reports whether t is one of the declared tiers.
func (t Tier) IsValid() bool {
	return t == TierMember || t == TierTrusted || t == TierPrivilegedMember
}

func (t Tier) String() string { return string(t) }

// Action returns the permit action of tier t, or "" for an invalid tier.
func (t Tier) Action() string {
	switch t {
	case TierMember:
		return MemberAction{}.ObjectType()
	case TierTrusted:
		return TrustedAction{}.ObjectType()
	case TierPrivilegedMember:
		return PrivilegedMemberAction{}.ObjectType()
	}
	return ""
}

func (*Tier) ObjectType() string                    { return "mod.user.tier" }
func (*Tier) UnderlyingPrimitive() string           { return "string8" }
func (t Tier) WriteTo(w io.Writer) (int64, error)   { return astral.String8(t).WriteTo(w) }
func (t *Tier) ReadFrom(r io.Reader) (int64, error) { return (*astral.String8)(t).ReadFrom(r) }
func (t Tier) MarshalJSON() ([]byte, error)         { return json.Marshal(string(t)) }
func (t *Tier) UnmarshalJSON(b []byte) error        { return json.Unmarshal(b, (*string)(t)) }

func init() {
	var tier Tier
	astral.MustAdd(&tier)
}
