package auth

import (
	"encoding/json"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

func TestIssueQuestionRoundTrip(t *testing.T) {
	typ := registered(t, "test.auth.issue.app_action", checkField())
	q := &IssueQuestion{
		Issuer:  astral.GenerateIdentity(),
		Subject: astral.GenerateIdentity(),
		Clause:  &Clause{Type: astral.String8(typ), Constraints: bundleOf(astral.NewString8("a"))},
	}
	want, err := astral.ResolveObjectID(q)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := astral.EncodeBytes(q)
	if err != nil {
		t.Fatal(err)
	}
	binary, err := astral.DecodeAs[*IssueQuestion](raw)
	if err != nil {
		t.Fatal(err)
	}
	text, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	var fromJSON IssueQuestion
	if err = json.Unmarshal(text, &fromJSON); err != nil {
		t.Fatalf("%v (from %s)", err, text)
	}
	for name, o := range map[string]*IssueQuestion{"binary": binary, "json": &fromJSON} {
		if got, err := astral.ResolveObjectID(o); err != nil || !got.IsEqual(want) {
			t.Errorf("%s: ID %v (%v), want %v", name, got, err, want)
		}
	}
}

// TestIssueQuestionIsNoAction: no clause names the question, and auth.authorize refuses it.
func TestIssueQuestionIsNoAction(t *testing.T) {
	if _, ok := ActorOf(&IssueQuestion{}); ok {
		t.Error("the question counts as an action")
	}
	if ValidateClause(&Clause{Type: astral.String8(IssueQuestion{}.ObjectType())}, false) == nil {
		t.Error("a clause may name the question")
	}
}
