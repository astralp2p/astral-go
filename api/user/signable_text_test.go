package user

import (
	"math"
	"testing"
	"time"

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
// signs, at its widest inputs: an identity always prints as 66 hex
// characters, and a time prints with a four-digit year at most. Each type that
// adds a signable text adds its row here.
func TestEverySignableTextIsAsciiAndWithin240Bytes(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	latest := astral.Time(time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC))

	contractRequest := &ContractRequest{FiledBy: issuer, Identity: subject, Timeout: latest}

	rows := map[string]string{
		"expulsion": (&Expulsion{Issuer: issuer, Subject: subject, ExpelledAt: latest}).SignableText(),
		// the codec writes the permit count as a uint32
		"contract request": contractRequestText(contractRequest, math.MaxUint32),
		"expel request":    (&ExpelRequest{FiledBy: issuer, Subject: subject, Timeout: latest}).SignableText(),
	}
	for _, tier := range Tiers {
		c, err := NewMembership(issuer, subject, tier, sampleRequestID(), time.Hour)
		if err != nil {
			t.Fatalf("membership %v: %v", tier, err)
		}
		c.ExpiresAt = latest
		rows["membership "+tier.String()] = c.SignableText()
	}

	for name, text := range rows {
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
}
