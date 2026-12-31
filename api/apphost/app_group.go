package apphost

import (
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

const (
	// MaxAppGroupName is the longest Name of an AppGroup, in bytes.
	MaxAppGroupName = 64
	// MaxAppGroupPurpose is the longest Purpose of an AppGroup, in bytes.
	MaxAppGroupPurpose = 32
)

// AppGroup is a named group of apps in a swarm. A hosted app creates it through its host, which signs it. Name is for
// people and tells one group of the swarm from another; Purpose is what apps look for, and groups may share one.
//
// The ID of a group is the entry ID of its SignedAppGroup.
type AppGroup struct {
	Host      *astral.Identity // the host of CreatedBy; signer
	CreatedBy *astral.Identity // the app that creates the group, its first member
	CreatedAt astral.Time
	Name      astral.String8 // 1 to MaxAppGroupName bytes of printable UTF-8, no space at either end
	Purpose   astral.String8 // 1 to MaxAppGroupPurpose bytes of a-z, 0-9, '.', '_' and '-'
}

var _ crypto.SignableTextObject = &AppGroup{}

func (AppGroup) ObjectType() string { return "mod.apphost.app_group" }

func (g AppGroup) WriteTo(w io.Writer) (int64, error)     { return astral.Objectify(&g).WriteTo(w) }
func (g *AppGroup) ReadFrom(src io.Reader) (int64, error) { return astral.Objectify(g).ReadFrom(src) }

func (g AppGroup) MarshalJSON() ([]byte, error)  { return astral.Objectify(&g).MarshalJSON() }
func (g *AppGroup) UnmarshalJSON(b []byte) error { return astral.Objectify(g).UnmarshalJSON(b) }

func (g *AppGroup) SignableHash() []byte { return signableHash(g) }

// SignableText: <host> creates an app group for <created by> with purpose <purpose>
//
// why no Name: it may hold any printable UTF-8, and the line is printable ASCII.
func (g *AppGroup) SignableText() string {
	purpose := "invalid"
	if validGroupPurpose(string(g.Purpose)) {
		purpose = string(g.Purpose)
	}
	return fmt.Sprintf("%s creates an app group for %s with purpose %s", g.Host.String(), g.CreatedBy.String(), purpose)
}

// ValidBody reports whether the group's own fields are well formed. It checks no signature and no contract.
func (g *AppGroup) ValidBody() bool {
	return !g.Host.IsZero() && !g.CreatedBy.IsZero() && validGroupName(string(g.Name)) && validGroupPurpose(string(g.Purpose))
}

func validGroupName(s string) bool {
	return s != "" && len(s) <= MaxAppGroupName && utf8.ValidString(s) && strings.TrimSpace(s) == s &&
		!strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) })
}

func validGroupPurpose(s string) bool {
	return s != "" && len(s) <= MaxAppGroupPurpose && !strings.ContainsFunc(s, func(r rune) bool {
		return !strings.ContainsRune("abcdefghijklmnopqrstuvwxyz0123456789._-", r)
	})
}

// SignedAppGroup is the SwarmState form of an AppGroup.
type SignedAppGroup struct {
	*AppGroup
	HostSig *crypto.Signature
}

func (SignedAppGroup) ObjectType() string { return "mod.apphost.signed_app_group" }

func (g SignedAppGroup) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&g).WriteTo(w) }
func (g *SignedAppGroup) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(g).ReadFrom(src)
}

func (g SignedAppGroup) MarshalJSON() ([]byte, error)  { return astral.Objectify(&g).MarshalJSON() }
func (g *SignedAppGroup) UnmarshalJSON(b []byte) error { return astral.Objectify(g).UnmarshalJSON(b) }

// IsNil guards against both a nil receiver and an embedded nil body.
func (g *SignedAppGroup) IsNil() bool { return g == nil || g.AppGroup == nil }

// AppGroupInfo is a group as apphost.list_group answers it.
type AppGroupInfo struct {
	ID        *astral.ObjectID // the entry ID of the group's SignedAppGroup
	Name      astral.String8   // unique in the swarm; apphost.join_group takes it
	Purpose   astral.String8
	CreatedBy *astral.Identity
	CreatedAt astral.Time
	Members   []*astral.Identity // the apps in the group now
}

func (AppGroupInfo) ObjectType() string { return "mod.apphost.app_group_info" }

func (g AppGroupInfo) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&g).WriteTo(w) }
func (g *AppGroupInfo) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(g).ReadFrom(src)
}

func (g AppGroupInfo) MarshalJSON() ([]byte, error)  { return astral.Objectify(&g).MarshalJSON() }
func (g *AppGroupInfo) UnmarshalJSON(b []byte) error { return astral.Objectify(g).UnmarshalJSON(b) }

func init() { astral.MustAdd(&AppGroup{}, &SignedAppGroup{}, &AppGroupInfo{}) }
