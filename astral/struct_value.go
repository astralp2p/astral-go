package astral

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
)

// emptyObjectReflectType is the reflect.Type of the EmptyObject no-payload marker. BlueprintFromType
// excludes embedded EmptyObject fields from the derived schema (blueprint_reflect.go); the
// reflection codec mirrors that exclusion so the field-index walk stays aligned with
// `bp.Fields[i]` for any helper that iterates both in lock-step.
var emptyObjectReflectType = reflect.TypeOf(EmptyObject{})

// objectTyperReflectType lets structValue test a struct's method set without copying the struct.
var objectTyperReflectType = reflect.TypeFor[ObjectTyper]()

// structValue is the reflective codec of a struct. Unless root, it hands off to the
// struct's own codec methods when the struct has them; root marks the struct Objectify
// wraps, whose own methods call this codec, so a hand-off would loop.
type structValue struct {
	reflect.Value
	root bool
}

var _ Object = &structValue{}

// astral:blueprint-ignore
func (s structValue) ObjectType() string {
	// why: test the method set before taking the value. s.Interface() copies the struct,
	// mutex included; s.Type() holds the same value-receiver methods the copy would.
	if s.Type().Implements(objectTyperReflectType) {
		return s.Interface().(ObjectTyper).ObjectType()
	}

	return ""
}

func (s structValue) WriteTo(w io.Writer) (n int64, err error) {
	// why: the zero structValue holds no struct, and every accessor of its Value panics.
	// It writes nothing, as a zero Runtime carrier does.
	if !s.Value.IsValid() {
		return 0, nil
	}

	ow, gerr := enterWriter(w, frameName("struct"))
	defer ow.exit()
	if gerr != nil {
		return 0, gerr
	}
	w = ow

	var m int64
	var o Object

	// use struct's own WriteTo only if it's not a root element to avoid infinite loops
	if !s.root {
		if o, ok := addrFirst[Object](s.Value); ok {
			return o.WriteTo(w)
		}
	}

	for i := range s.NumField() {
		var f = s.Field(i)
		if !f.CanInterface() {
			continue
		}
		if s.Type().Field(i).Type == emptyObjectReflectType {
			continue
		}

		o, err = objectify(f)
		if err != nil {
			return
		}

		m, err = o.WriteTo(w)
		n += m
		if err != nil {
			return
		}
	}

	return
}

func (s structValue) ReadFrom(r io.Reader) (n int64, err error) {
	// why: the zero structValue holds no struct, and every accessor of its Value panics.
	// It reads nothing, as a zero Runtime carrier does.
	if !s.Value.IsValid() {
		return 0, nil
	}

	or, gerr := enterReader(r, frameName("struct"))
	defer or.exit()
	if gerr != nil {
		return 0, gerr
	}
	r = or

	var m int64
	var o Object

	// if the struct is non-root and an object, use its own ReadFrom
	if !s.root {
		if o, ok := addrFirst[Object](s.Value); ok {
			return o.ReadFrom(r)
		}
	}

	for i := range s.NumField() {
		var f = s.Field(i)
		if !f.CanInterface() {
			continue
		}
		if s.Type().Field(i).Type == emptyObjectReflectType {
			continue
		}

		o, err = objectify(f)
		if err != nil {
			return
		}

		m, err = o.ReadFrom(r)
		n += m
		if err != nil {
			return
		}
	}

	return
}

var (
	jsonMarshalerReflectType   = reflect.TypeFor[json.Marshaler]()
	jsonUnmarshalerReflectType = reflect.TypeFor[json.Unmarshaler]()
)

// flattenedEmbedded reports whether field i is an embedded struct whose fields JSON writes beside the outer struct's
// own, as encoding/json does, so the same object has one JSON shape wherever it is written. An embedded type with its
// own JSON codec stays a named field: encoding/json would promote that codec to the outer struct instead.
func (s structValue) flattenedEmbedded(i int) bool {
	f := s.Type().Field(i)
	if !f.Anonymous || f.Type.Kind() != reflect.Struct || !f.IsExported() {
		return false
	}

	p := reflect.PointerTo(f.Type)

	return !p.Implements(jsonMarshalerReflectType) && !p.Implements(jsonUnmarshalerReflectType)
}

func (s structValue) MarshalJSON() ([]byte, error) {
	// if the struct is non-root try to cast it to a json.Marshaler
	if !s.root {
		if o, ok := addrFirst[json.Marshaler](s.Value); ok {
			return o.MarshalJSON()
		}
	}

	var v = map[string]json.RawMessage{}

	if err := s.marshalFields(v); err != nil {
		return nil, err
	}

	return json.Marshal(v)
}

func (s structValue) marshalFields(v map[string]json.RawMessage) error {
	for i := range s.NumField() {
		f := s.Field(i)

		// skip unexported fields
		if !f.CanInterface() {
			continue
		}
		if s.Type().Field(i).Type == emptyObjectReflectType {
			continue
		}

		if s.flattenedEmbedded(i) {
			if err := (structValue{Value: f}).marshalFields(v); err != nil {
				return err
			}
			continue
		}

		fobject, err := objectify(f)
		if err != nil {
			return err
		}

		fname := s.Type().Field(i).Name

		if _, dup := v[fname]; dup {
			return fmt.Errorf("json field %s is written twice", fname)
		}

		v[fname], err = fobject.MarshalJSON()
		if err != nil {
			return err
		}
	}

	return nil
}

func (s structValue) UnmarshalJSON(data []byte) error {
	// if the struct is non-root try to cast it to a json.Unmarshaler
	if !s.root {
		if o, ok := addrFirst[json.Unmarshaler](s.Value); ok {
			return o.UnmarshalJSON(data)
		}
	}

	var fields map[string]json.RawMessage

	err := json.Unmarshal(data, &fields)
	if err != nil {
		return err
	}

	// convert all keys to lowercase
	for k, v := range fields {
		l := strings.ToLower(k)
		if k == l {
			continue
		}
		if _, dup := fields[l]; dup {
			return errors.New("object has duplicate fields due to case insensitivity")
		}
		fields[l] = v
		delete(fields, k)
	}

	if err := s.unmarshalFields(fields); err != nil {
		return err
	}

	if len(fields) > 0 {
		return errors.New("excess fields in json object")
	}

	return nil
}

// unmarshalFields reads the struct's fields out of the lowercased keys and removes the keys it reads.
func (s structValue) unmarshalFields(fields map[string]json.RawMessage) error {
	for i := range s.NumField() {
		f := s.Field(i)

		// skip unexported fields
		if !f.CanInterface() {
			continue
		}
		if s.Type().Field(i).Type == emptyObjectReflectType {
			continue
		}

		if s.flattenedEmbedded(i) {
			if err := (structValue{Value: f}).unmarshalFields(fields); err != nil {
				return err
			}
			continue
		}

		fname := strings.ToLower(s.Type().Field(i).Name)

		jdata, ok := fields[fname]
		if !ok {
			continue
		}

		fobject, err := objectify(f)
		if err != nil {
			return err
		}

		err = fobject.UnmarshalJSON(jdata)
		if err != nil {
			return err
		}

		delete(fields, fname)
	}

	return nil
}
