package auth

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// IssueQuestion is the question a node puts to an external authority of the type Clause names: may Issuer, the node,
// give Subject a contract that carries Clause.
type IssueQuestion struct {
	Issuer  *astral.Identity
	Subject *astral.Identity
	Clause  *Clause
}

func (IssueQuestion) ObjectType() string { return "mod.auth.issue_question" }

func (q IssueQuestion) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&q).WriteTo(w)
}

func (q *IssueQuestion) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(q).ReadFrom(r)
}

func (q IssueQuestion) MarshalJSON() ([]byte, error)  { return astral.Objectify(&q).MarshalJSON() }
func (q *IssueQuestion) UnmarshalJSON(b []byte) error { return astral.Objectify(q).UnmarshalJSON(b) }

func init() { astral.MustAdd(&IssueQuestion{}) }
