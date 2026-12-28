package services

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/astralp2p/astral-go/api/services"
	"github.com/astralp2p/astral-go/astral"
)

// looseUpdate is a services.update whose Info keeps the members this program
// has no blueprint for. Its fields follow services.Update.
type looseUpdate struct {
	Available  astral.Bool
	Name       astral.String8
	ProviderID *astral.Identity
	Info       *looseInfo
}

func (u *looseUpdate) update() *services.Update {
	if u == nil {
		return nil
	}
	out := &services.Update{Available: u.Available, Name: u.Name, ProviderID: u.ProviderID}
	if u.Info != nil {
		out.Info = &u.Info.Bundle
	}
	return out
}

// looseTaggedUpdate is a services.tagged_update holding a looseUpdate. Its
// fields follow services.TaggedUpdate.
type looseTaggedUpdate struct {
	Open   astral.Bool
	Update *looseUpdate
}

// looseInfo is a bundle that keeps a member without a blueprint as an
// astral.UnparsedObject.
//
// why not in astral.Bundle: contract clauses hold their constraints in a
// bundle, and a constraint nobody can read must fail there.
type looseInfo struct{ astral.Bundle }

func (i *looseInfo) ReadFrom(r io.Reader) (n int64, err error) {
	var count astral.Uint32
	n, err = count.ReadFrom(r)
	if err != nil {
		return n, err
	}
	for range count {
		var member astral.Bytes32
		m, err := member.ReadFrom(r)
		n += m
		if err != nil {
			return n, err
		}
		o, err := decodeMember(member)
		if err != nil {
			return n, err
		}
		if err := i.Append(o); err != nil {
			return n, err
		}
	}
	return n, nil
}

// decodeMember decodes one bundle member, a type followed by its payload.
func decodeMember(member []byte) (astral.Object, error) {
	o, _, err := astral.Decode(bytes.NewReader(member))
	if !errors.Is(err, astral.ErrBlueprintNotFound) {
		return o, err
	}
	r := bytes.NewReader(member)
	var typ astral.ObjectType
	if _, err := typ.ReadFrom(r); err != nil {
		return nil, err
	}
	return astral.NewUnparsedObject(typ.String(), member[len(member)-r.Len():]), nil
}

// decodeOffering decodes an offering the channel left unparsed because its
// Info holds a member without a blueprint.
func decodeOffering(o *astral.UnparsedObject) (astral.Object, error) {
	switch o.Type {
	case services.Update{}.ObjectType():
		var u looseUpdate
		if err := decodeFields(o, &u); err != nil {
			return nil, err
		}
		return u.update(), nil
	case services.TaggedUpdate{}.ObjectType():
		var t looseTaggedUpdate
		if err := decodeFields(o, &t); err != nil {
			return nil, err
		}
		return &services.TaggedUpdate{Open: t.Open, Update: t.Update.update()}, nil
	default:
		return nil, astral.NewErrUnexpectedObject(o)
	}
}

func decodeFields(o *astral.UnparsedObject, fields any) error {
	_, err := astral.Objectify(fields).ReadFrom(bytes.NewReader(o.Payload))
	if errors.Is(err, io.EOF) {
		// why: io.EOF means the stream ended, and here only the payload did.
		err = io.ErrUnexpectedEOF
	}
	if err != nil {
		return fmt.Errorf("decode %s: %w", o.Type, err)
	}
	return nil
}
