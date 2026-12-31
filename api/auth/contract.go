package auth

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// Contract is the unsigned body of an authorization grant from Issuer to Subject.
// Wrap it in SignedContract before indexing or verifying.
type Contract struct {
	Issuer  *astral.Identity
	Subject *astral.Identity
	Clauses []*Clause

	ExpiresAt astral.Time

	// RequestID names the request this contract answers: the entry ID
	// (astral.ResolveObjectID) of the stored signed request, not the ID of the
	// request body: an api/user.SignedContractRequest for the link its approver
	// proposes, or an api/user.SignedJoinRequest for the membership the user
	// signs. Nil when the contract answers no stored request.
	//
	// The link never adds or redirects authority: a contract has authority only
	// when both its issuer and its subject signed it.
	//
	// why a request, not its answer: the Approval and the ContractProposal that
	// carry this contract name the request too, and an entry cannot name an
	// entry that contains it.
	// why last: fields encode in order with no tags; appending keeps the
	// earlier fields at their offsets. New swarms only (D11): a contract
	// encoded with another field layout does not decode.
	RequestID *astral.ObjectID
}

type Clause struct {
	Type        astral.String8 // object type of a role or an action
	Constraints *astral.Bundle // list of constraints
	Delegation  astral.Uint8   // hops allowed below a link carrying this clause; 0 = non-delegable
}

var _ astral.Object = &Clause{}
var _ crypto.SignableTextObject = &Contract{}

func (Clause) ObjectType() string { return "mod.auth.clause" }

func (p Clause) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&p).WriteTo(w) }

// ReadFrom keeps a constraint whose type this process has no blueprint for as an *astral.UnparsedObject, so the
// contract still decodes and encodes to the bytes its parties signed. Such a clause allows nothing.
func (p *Clause) ReadFrom(r io.Reader) (n int64, err error) {
	var c struct {
		Type        astral.String8
		Constraints *constraints
		Delegation  astral.Uint8
	}
	if n, err = astral.Objectify(&c).ReadFrom(r); err != nil {
		return n, err
	}
	*p = Clause{Type: c.Type, Delegation: c.Delegation}
	if c.Constraints != nil {
		p.Constraints = &c.Constraints.Bundle
	}
	return n, nil
}

// constraints is a bundle that reads a member of an unknown type instead of failing on it.
type constraints struct{ astral.Bundle }

func (c *constraints) ReadFrom(r io.Reader) (int64, error) { return c.ReadFromUnparsed(r) }

func (p Clause) MarshalJSON() ([]byte, error)  { return astral.Objectify(&p).MarshalJSON() }
func (p *Clause) UnmarshalJSON(b []byte) error { return astral.Objectify(p).UnmarshalJSON(b) }

// Allows reports whether the clause names the type of a and its constraints accept a. A constraint of a type this
// process does not know accepts nothing, and neither does one on an action of a type registered at runtime, which
// only an external authority judges.
func (p *Clause) Allows(a astral.Object) bool {
	_, unparsed := unparsedConstraint(p.Constraints)
	if string(p.Type) != a.ObjectType() || unparsed {
		return false
	}
	if ca, ok := a.(Constrainable); ok {
		return ca.ApplyConstraints(p.Constraints)
	}
	return NoConstraints(p.Constraints)
}

// unparsedConstraint returns the first constraint of a type this process has no blueprint for.
func unparsedConstraint(cs *astral.Bundle) (*astral.UnparsedObject, bool) {
	if cs == nil {
		return nil, false
	}
	return astral.First[*astral.UnparsedObject](cs.Objects())
}

func (c *Contract) HasClause(typ string) []*Clause {
	if c.Clauses == nil {
		return nil
	}
	var result []*Clause
	for _, p := range c.Clauses {
		if string(p.Type) == typ {
			result = append(result, p)
		}
	}
	return result
}

func (Contract) ObjectType() string { return "mod.auth.contract" }

func (c Contract) WriteTo(w io.Writer) (int64, error)   { return astral.Objectify(&c).WriteTo(w) }
func (c *Contract) ReadFrom(r io.Reader) (int64, error) { return astral.Objectify(c).ReadFrom(r) }

func (c Contract) MarshalJSON() ([]byte, error)  { return astral.Objectify(&c).MarshalJSON() }
func (c *Contract) UnmarshalJSON(b []byte) error { return astral.Objectify(c).UnmarshalJSON(b) }

func (c *Contract) SignableHash() []byte {
	id, err := astral.ResolveObjectID(c)
	if err != nil {
		return nil
	}
	return id.Hash[:]
}

// MaxContractTextLen is the longest SignableText of a contract: a text signer
// such as a Coldcard signs at most 240 bytes, and the commitment prefix
// "[<20 base64 characters>] " takes 23 of them (astrald mod/crypto).
const MaxContractTextLen = 240 - 23

// SignableText is one fixed-shape ASCII line of at most MaxContractTextLen
// bytes:
//
//	<issuer> grants <subject> <actions> depth <d> until <YYYY-MM-DD hh:mm:ss>
//
// <actions> lists the distinct clause types in clause order, comma
// separated, each by its actionWord. When the line has no room for every
// type, or a type has no actionWord, the list ends with "+<n>", the
// number of types not shown; a contract without clauses shows "none".
// <d> is the largest Delegation among the clauses. Constraints are not shown;
// they only narrow a clause. So the text never shows a grant narrower than the
// one signed. The commitment the signer prefixes binds everything else,
// RequestID included.
//
// why one depth for all clauses: a Coldcard must fit a membership signed by the user key.
func (c *Contract) SignableText() string {
	return contractText(c, c.summarize())
}

// ClauseWorder is implemented by a role or action type whose clause names itself by
// a short word in a contract's signable text, e.g. "member" for swarm_member_role.
//
// A word longer than MaxClauseWordLen or outside [a-z_] is ignored.
type ClauseWorder interface {
	ClauseWord() string
}

// MaxClauseWordLen is the longest ClauseWord a contract's signable text carries.
//
// why 17: the signable text's worst case, sized for a 17-byte word, fits a
// Coldcard, and manage_user_data (16) is the longest declared word; a smaller
// cap would only narrow which words an action may declare.
const MaxClauseWordLen = 17

// actionWord returns how a contract's signable text names action: its
// ClauseWord when its registered type declares a valid one, else
// "<module>.<name>" for an action type "mod.<module>.<name>_action" whose
// parts are in [a-z0-9_]. It returns false for any other action, which the
// text counts but does not name.
//
// why only these shapes: a word holds no '.' and a shortened type holds one,
// so a shortened type renders like no word and no other type; both use only
// [a-z0-9_.], so no action forges the line's separators.
func actionWord(action string) (string, bool) {
	if w, ok := astral.New(action).(ClauseWorder); ok {
		if word := w.ClauseWord(); validClauseWord(word) {
			return word, true
		}
	}
	rest, ok := strings.CutPrefix(action, "mod.")
	if !ok {
		return "", false
	}
	rest, ok = strings.CutSuffix(rest, "_action")
	if !ok {
		return "", false
	}
	module, name, ok := strings.Cut(rest, ".")
	if !ok || !actionPart(module) || !actionPart(name) {
		return "", false
	}
	return module + "." + name, true
}

func validClauseWord(w string) bool {
	if w == "" || len(w) > MaxClauseWordLen {
		return false
	}
	for i := 0; i < len(w); i++ {
		if (w[i] < 'a' || w[i] > 'z') && w[i] != '_' {
			return false
		}
	}
	return true
}

func actionPart(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if (s[i] < 'a' || s[i] > 'z') && (s[i] < '0' || s[i] > '9') && s[i] != '_' {
			return false
		}
	}
	return true
}

// clauseSummary is what a contract's signable text shows of its clauses.
type clauseSummary struct {
	words  []string // the actionWord of each distinct action that has one, in clause order
	hidden uint64   // distinct actions without an actionWord
	depth  uint8    // the largest Delegation
}

func (c *Contract) summarize() clauseSummary {
	var s clauseSummary
	seen := make(map[string]bool, len(c.Clauses))
	for _, p := range c.Clauses {
		if p == nil {
			continue
		}
		s.depth = max(s.depth, uint8(p.Delegation))
		if seen[string(p.Type)] {
			continue
		}
		seen[string(p.Type)] = true
		if w, ok := actionWord(string(p.Type)); ok {
			s.words = append(s.words, w)
		} else {
			s.hidden++
		}
	}
	return s
}

// contractText takes the summary apart from c so a test can render the worst
// case, e.g. math.MaxUint32 hidden actions, without building that many permits.
func contractText(c *Contract, s clauseSummary) string {
	head := c.Issuer.String() + " grants " + c.Subject.String() + " "
	tail := fmt.Sprintf(" depth %d until %s", s.depth, c.ExpiresAt.Time().Format("2006-01-02 15:04:05"))
	return head + actionList(s, MaxContractTextLen-len(head)-len(tail)) + tail
}

// actionList renders the longest prefix of s.words that fits in budget bytes
// together with the "+<n>" count of the actions left out.
func actionList(s clauseSummary, budget int) string {
	if len(s.words) == 0 && s.hidden == 0 {
		return "none"
	}
	total := uint64(len(s.words)) + s.hidden
	shown, used := 0, 0
	for _, w := range s.words {
		next := used + len(w)
		if shown > 0 {
			next++ // the comma before w
		}
		if next+overflowLen(shown+1, total) > budget {
			break
		}
		shown, used = shown+1, next
	}
	list := strings.Join(s.words[:shown], ",")
	if left := total - uint64(shown); left > 0 {
		if shown > 0 {
			list += ","
		}
		list += "+" + strconv.FormatUint(left, 10)
	}
	return list
}

// overflowLen is the length of the ",+<n>" or "+<n>" a list of shown words out
// of total actions ends with, or 0 when every action is shown.
func overflowLen(shown int, total uint64) int {
	left := total - uint64(shown)
	if left == 0 {
		return 0
	}
	n := 1 + len(strconv.FormatUint(left, 10))
	if shown > 0 {
		n++
	}
	return n
}

func init() {
	astral.MustAdd(&Contract{})
	astral.MustAdd(&Clause{})
}
