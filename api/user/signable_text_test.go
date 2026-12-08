package user

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// textSignerLimit is the longest message a text signer such as a Coldcard
// signs. astrald mod/crypto signs "[<commitment>] <text>", where the
// commitment is 20 base64 characters, so a SignableText has
// commitmentPrefixLen bytes less.
const (
	textSignerLimit     = 240
	commitmentPrefixLen = len("[") + 20 + len("] ")
)

// TestEverySignableTextIsAsciiAndWithin240Bytes covers each text the user key
// signs, and each other signable text of this package, such as the carrier's
// JoinRequest, at its widest inputs: an identity always prints as 66 hex
// characters, and a time prints with a four-digit year at most. Each type that
// adds a signable text adds its row here.
func TestEverySignableTextIsAsciiAndWithin240Bytes(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	latest := astral.Time(time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC))

	rows := map[string]crypto.SignableTextObject{
		"expulsion":     &Expulsion{Issuer: issuer, Subject: subject, ExpelledAt: latest},
		"approval":      &Approval{Issuer: issuer, RequestID: widestRequestID()},
		"decline":       &Decline{Issuer: issuer, RequestID: widestRequestID()},
		"expel request": &ExpelRequest{FiledBy: issuer, Subject: subject, Timeout: latest},
		"join request":  &JoinRequest{Joiner: subject, Carrier: issuer, Tier: TierPrivilegedMember, Timeout: latest},
		"join request, invalid tier": &JoinRequest{
			Joiner: subject, Carrier: issuer, Tier: Tier(strings.Repeat("x", 255)), Timeout: latest,
		},
		"contract proposal": &ContractProposal{
			Contract:   &auth.Contract{Issuer: issuer, Subject: subject, ExpiresAt: latest, RequestID: sampleRequestID()},
			ProposedBy: issuer,
		},
		// a text the host key signs
		"apphost register identity request": widestApphostRegisterRequest(issuer, latest),
	}
	for _, tier := range Tiers {
		c, err := NewMembership(issuer, subject, tier, sampleRequestID(), time.Hour)
		if err != nil {
			t.Fatalf("membership %v: %v", tier, err)
		}
		c.ExpiresAt = latest
		rows["membership "+tier.String()] = c
	}

	// textRows holds the texts of inputs too big to build as an object.
	textRows := map[string]string{
		// the codec writes the permit count as a uint32, so it prints in at
		// most 10 digits. math.MaxInt32 has as many and fits a 32-bit int.
		"contract request, most permits": contractRequestText(
			&ContractRequest{FiledBy: issuer, Identity: subject, Timeout: latest}, math.MaxInt32),
	}

	for name, obj := range rows {
		checkSignableText(t, name, obj.SignableText())
	}
	for name, text := range textRows {
		checkSignableText(t, name, text)
	}
}

// checkSignableText checks that text is ASCII and that the message a text
// signer signs for it is within textSignerLimit.
func checkSignableText(t *testing.T, name, text string) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		for i := 0; i < len(text); i++ {
			if text[i] >= 0x80 {
				t.Fatalf("byte %d of %q is not ASCII", i, text)
			}
		}
		if n := commitmentPrefixLen + len(text); n > textSignerLimit {
			t.Fatalf("signed message is %d bytes, over %d: %q", n, textSignerLimit, text)
		}
	})
}
