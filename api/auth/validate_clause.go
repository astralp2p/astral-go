package auth

import (
	"errors"
	"fmt"

	"github.com/astralp2p/astral-go/astral"
)

var errMissingType = errors.New("missing type")
var errUnknownType = errors.New("unknown type")
var errRequiresConstraints = errors.New("requires constraints")

func ValidateClause(p *Clause) error {
	if p == nil || p.Type == "" {
		return fmt.Errorf("%w: %v", ErrInvalidClause, errMissingType)
	}
	action := string(p.Type)

	prototype := astral.New(action)
	if prototype == nil {
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, action, errUnknownType)
	}

	constrained := p.Constraints != nil && len(p.Constraints.Objects()) > 0

	if c, ok := prototype.(Constrainable); ok && !constrained && !c.ApplyConstraints(nil) {
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, action, errRequiresConstraints)
	}

	if v, ok := prototype.(ConstraintValidator); ok && constrained {
		if err := v.ValidateConstraints(p.Constraints); err != nil {
			return fmt.Errorf("%w: %s: %v", ErrInvalidClause, action, err)
		}
	}

	return nil
}
