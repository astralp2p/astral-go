package user

import (
	"testing"
	"time"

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
// signs, at its widest inputs: an identity always prints as 66 hex
// characters, and a time prints with a four-digit year at most. Each type that
// adds a signable text adds its row here.
func TestEverySignableTextIsAsciiAndWithin240Bytes(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	latest := astral.Time(time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC))

	rows := map[string]crypto.SignableTextObject{
		"expulsion": &Expulsion{Issuer: issuer, Subject: subject, ExpelledAt: latest},
	}
	for _, tier := range Tiers {
		c, err := NewMembership(issuer, subject, tier, sampleRequestID(), time.Hour)
		if err != nil {
			t.Fatalf("membership %v: %v", tier, err)
		}
		c.ExpiresAt = latest
		rows["membership "+tier.String()] = c
	}

	for name, obj := range rows {
		t.Run(name, func(t *testing.T) {
			text := obj.SignableText()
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
