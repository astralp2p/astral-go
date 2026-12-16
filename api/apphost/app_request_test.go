package apphost

import (
	"strings"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
)

// vectorAppRequest is filed by the key of seed 1, the app, about the key of
// seed 2, at timeWithNanos and answerable for the default hour.
func vectorAppRequest() *AppRequest {
	_, app := vectorKey(1)
	_, subject := vectorKey(2)
	return &AppRequest{
		FiledBy: app,
		FiledAt: astral.Time(timeWithNanos()),
		Timeout: astral.Time(timeWithNanos().Add(user.RequestTimeout)),
		Subject: subject,
		Intent:  "open the door",
	}
}

// signedAppRequest signs r with the key of seed 1, the key of its vector app.
func signedAppRequest(t *testing.T, r *AppRequest) *SignedAppRequest {
	t.Helper()
	priv, _ := vectorKey(1)
	return &SignedAppRequest{AppRequest: r, FiledBySig: signHash(t, priv, r)}
}

func TestAppRequestValidBody(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(r *AppRequest)
		want   bool
	}{
		{"valid", func(r *AppRequest) {}, true},
		{"nil filed by", func(r *AppRequest) { r.FiledBy = nil }, false},
		{"nil subject", func(r *AppRequest) { r.Subject = nil }, false},
		{"empty intent", func(r *AppRequest) { r.Intent = "" }, false},
		{"intent of 1 byte", func(r *AppRequest) { r.Intent = "x" }, true},
		{"intent of 64 bytes", func(r *AppRequest) { r.Intent = astral.String8(strings.Repeat("a", MaxAppIntent)) }, true},
		{"intent of 65 bytes", func(r *AppRequest) { r.Intent = astral.String8(strings.Repeat("a", MaxAppIntent+1)) }, false},
		{"intent with a control byte", func(r *AppRequest) { r.Intent = "open\ndoor" }, false},
		{"intent with a high byte", func(r *AppRequest) { r.Intent = "open\x7f" }, false},
		{"intent with UTF-8", func(r *AppRequest) { r.Intent = "otwórz" }, false},
		{"timeout at the limit", func(r *AppRequest) { r.Timeout = astral.Time(r.FiledAt.Time().Add(user.RequestTimeout)) }, true},
		{"timeout past the limit", func(r *AppRequest) {
			r.Timeout = astral.Time(r.FiledAt.Time().Add(user.RequestTimeout + time.Nanosecond))
		}, false},
		{"timeout at FiledAt", func(r *AppRequest) { r.Timeout = r.FiledAt }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := vectorAppRequest()
			tc.mutate(r)
			if got := r.ValidBody(); got != tc.want {
				t.Errorf("ValidBody() = %v; want %v", got, tc.want)
			}
		})
	}
}

func TestNewAppRequestIsValid(t *testing.T) {
	_, app := vectorKey(1)
	_, subject := vectorKey(2)
	r := NewAppRequest(app, subject, "open the door")
	if !r.ValidBody() {
		t.Errorf("NewAppRequest is not valid: %+v", r)
	}
	if want := r.FiledAt.Time().Add(user.RequestTimeout); !r.Timeout.Time().Equal(want) {
		t.Errorf("Timeout = %v; want %v", r.Timeout.Time(), want)
	}
}

func TestAppRequestSignableText(t *testing.T) {
	r := vectorAppRequest()
	want := r.FiledBy.String() + " asks for open the door for " + r.Subject.String()
	if got := r.SignableText(); got != want {
		t.Errorf("SignableText() = %q; want %q", got, want)
	}
	if !r.Signer().IsEqual(r.FiledBy) {
		t.Errorf("Signer() = %v; want FiledBy", r.Signer())
	}

	// An Intent that ValidBody refuses shows as "invalid", whatever its bytes.
	for _, intent := range []string{"", "a\nb", strings.Repeat("\xff", 255)} {
		r.Intent = astral.String8(intent)
		want := r.FiledBy.String() + " asks for invalid for " + r.Subject.String()
		if got := r.SignableText(); got != want {
			t.Errorf("Intent %q: SignableText() = %q; want %q", intent, got, want)
		}
	}
}

// The widest valid line fits a Coldcard: 240 bytes with the hash prefix.
func TestAppRequestSignableTextWorstCase(t *testing.T) {
	r := &AppRequest{
		FiledBy: worstIdentity(),
		Subject: worstIdentity(),
		Intent:  astral.String8(strings.Repeat("~", MaxAppIntent)),
	}
	if text := r.SignableText(); len(text) != 211 {
		t.Errorf("text of %d bytes; want 211: %q", len(text), text)
	}
	line := signableLine(t, r, r.SignableText())
	if len(line) > 240 {
		t.Errorf("%d bytes, over 240: %q", len(line), line)
	}
}

func TestSignedAppRequestIsNil(t *testing.T) {
	var nilPtr *SignedAppRequest
	if !nilPtr.IsNil() || !(&SignedAppRequest{}).IsNil() {
		t.Error("a nil receiver or a nil body does not report IsNil")
	}
	if (&SignedAppRequest{AppRequest: vectorAppRequest()}).IsNil() {
		t.Error("a signed request reports IsNil")
	}
}
