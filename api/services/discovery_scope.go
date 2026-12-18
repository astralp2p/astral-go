package services

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// DiscoveryScope narrows a discovery clause to pairs of service and
// contributing node. It allows a pair when one of its rules does.
type DiscoveryScope struct {
	Rules []*DiscoveryRule
}

func (DiscoveryScope) ObjectType() string { return "mod.services.discovery_scope" }

func (s DiscoveryScope) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&s).WriteTo(w)
}

func (s *DiscoveryScope) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(s).ReadFrom(r)
}

func (s DiscoveryScope) MarshalJSON() ([]byte, error)  { return astral.Objectify(&s).MarshalJSON() }
func (s *DiscoveryScope) UnmarshalJSON(b []byte) error { return astral.Objectify(s).UnmarshalJSON(b) }

// Allows reports whether one rule of s allows service on node.
func (s DiscoveryScope) Allows(service astral.String8, node *astral.Identity) bool {
	for _, rule := range s.Rules {
		if rule != nil && rule.Allows(service, node) {
			return true
		}
	}
	return false
}

// DiscoveryRule allows its Services on its Nodes. An empty Services list allows
// nothing; an empty Nodes list allows any node within reach.
type DiscoveryRule struct {
	Services []astral.String8
	Nodes    []*astral.Identity
}

func (DiscoveryRule) ObjectType() string { return "mod.services.discovery_rule" }

func (r DiscoveryRule) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *DiscoveryRule) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r DiscoveryRule) MarshalJSON() ([]byte, error)  { return astral.Objectify(&r).MarshalJSON() }
func (r *DiscoveryRule) UnmarshalJSON(b []byte) error { return astral.Objectify(r).UnmarshalJSON(b) }

// Allows reports whether r allows service on node.
func (r DiscoveryRule) Allows(service astral.String8, node *astral.Identity) bool {
	return r.allowsService(service) && r.allowsNode(node)
}

func (r DiscoveryRule) allowsService(service astral.String8) bool {
	for _, s := range r.Services {
		if s == service {
			return true
		}
	}
	return false
}

func (r DiscoveryRule) allowsNode(node *astral.Identity) bool {
	if len(r.Nodes) == 0 {
		return true
	}
	for _, n := range r.Nodes {
		if n != nil && node != nil && n.IsEqual(node) {
			return true
		}
	}
	return false
}

func init() {
	astral.MustAdd(&DiscoveryScope{})
	astral.MustAdd(&DiscoveryRule{})
}
