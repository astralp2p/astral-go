package services

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/astralp2p/astral-go/api/services"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/routing"
)

var status = astral.NewUnparsedObject("example.status", []byte{1, 2, 3})

func offering(t *testing.T, name string, info ...astral.Object) *services.Update {
	t.Helper()
	u := &services.Update{Available: true, Name: astral.String8(name), ProviderID: astral.GenerateIdentity(), Info: astral.NewBundle()}
	if err := u.Info.Append(info...); err != nil {
		t.Fatal(err)
	}
	return u
}

func payload(t *testing.T, o astral.Object) []byte {
	t.Helper()
	var buf bytes.Buffer
	if _, err := o.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// discoverStream runs Discover against a node that answers with objects.
func discoverStream(t *testing.T, objects ...astral.Object) []Event {
	t.Helper()
	c := clientFor(t, map[string]any{services.MethodDiscover: func(_ *astral.Context, q *routing.IncomingQuery, _ discoverArgs) error {
		ch := q.Accept()
		defer ch.Close()
		for _, o := range objects {
			if err := ch.Send(o); err != nil {
				return err
			}
		}
		return nil
	}})
	events, err := c.Discover(astral.NewContext(nil), []string{"player"}, false)
	if err != nil {
		t.Fatal(err)
	}
	var list []Event
	for ev := range events {
		list = append(list, ev)
	}
	return list
}

// An offering whose Info holds an unknown type arrives with that object as raw
// bytes, encodes to the bytes it arrived as, and does not end the stream.
func TestDiscoveryKeepsAnOfferingWithAnUnknownInfoType(t *testing.T) {
	known := &services.OperationsList{Operations: []astral.String8{"player.play"}}
	updates := []*services.Update{offering(t, "a", known), offering(t, "b", known, status), offering(t, "c")}

	for _, tagged := range []bool{false, true} {
		var stream []astral.Object
		for _, u := range updates {
			if tagged {
				stream = append(stream, &services.TaggedUpdate{Open: true, Update: u})
			} else {
				stream = append(stream, u)
			}
		}
		evs := discoverStream(t, append(stream, &astral.EOS{})...)
		if len(evs) != 4 || evs[3].Initial == nil || !evs[3].Initial.Complete {
			t.Fatalf("tagged %v: events %+v; want three offerings and a complete outcome", tagged, evs)
		}
		for i, u := range updates {
			ev := evs[i]
			if ev.Update == nil || (ev.Open != nil) != tagged || (tagged && !*ev.Open) {
				t.Fatalf("tagged %v: event %d is %+v", tagged, i, ev)
			}
			if got, want := payload(t, ev.Update), payload(t, u); !bytes.Equal(got, want) {
				t.Fatalf("tagged %v: offering %d encodes to %x; want %x", tagged, i, got, want)
			}
		}
		info := evs[1].Update.Info.Objects()
		if _, ok := info[0].(*services.OperationsList); !ok {
			t.Fatalf("tagged %v: the known member is %T", tagged, info[0])
		}
		if raw, ok := info[1].(*astral.UnparsedObject); !ok || !reflect.DeepEqual(raw, status) {
			t.Fatalf("tagged %v: the unknown member is %#v; want %#v", tagged, info[1], status)
		}
	}
}

// A payload that is malformed besides holding an unknown type ends the stream.
func TestDiscoveryEndsAtAMalformedInfo(t *testing.T) {
	whole := payload(t, offering(t, "b", status, &services.OperationsList{Operations: []astral.String8{"player.play"}}))
	badMember := offering(t, "b", status, astral.NewUnparsedObject(services.OperationsList{}.ObjectType(), []byte{0, 0, 0, 9}))
	duplicate := offering(t, "b", status)
	twice := payload(t, duplicate)
	member := twice[len(twice)-(4+1+len(status.Type)+len(status.Payload)):]
	twice = append(bytes.Clone(twice), member...)
	twice[len(twice)-2*len(member)-1] = 2 // the member count

	for name, p := range map[string][]byte{
		"truncated":        whole[:len(whole)-3],
		"malformed member": payload(t, badMember),
		"duplicate member": twice,
	} {
		t.Run(name, func(t *testing.T) {
			evs := discoverStream(t, astral.NewUnparsedObject("services.update", p), offering(t, "c"), &astral.EOS{})
			if len(evs) != 1 || evs[0].Err == nil {
				t.Fatalf("events %+v; want one error", evs)
			}
			if errors.Is(evs[0].Err, io.EOF) || errors.Is(evs[0].Err, ErrStreamEnded) {
				t.Fatalf("error %v reads as the end of the stream", evs[0].Err)
			}
		})
	}
}

// An unknown object that is not an offering still ends the stream.
func TestDiscoveryEndsAtAnUnknownObject(t *testing.T) {
	evs := discoverStream(t, status, &astral.EOS{})
	if len(evs) != 1 || evs[0].Err == nil {
		t.Fatalf("events %+v; want one error", evs)
	}
}

// The loose types read the fields of the types they stand in for.
func TestLooseTypesFollowTheWireTypes(t *testing.T) {
	for loose, wire := range map[reflect.Type]reflect.Type{
		reflect.TypeFor[looseUpdate]():       reflect.TypeFor[services.Update](),
		reflect.TypeFor[looseTaggedUpdate](): reflect.TypeFor[services.TaggedUpdate](),
	} {
		var got, want []string
		for f := range loose.NumField() {
			got = append(got, loose.Field(f).Name)
		}
		for f := range wire.NumField() {
			want = append(want, wire.Field(f).Name)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%v has the fields %v; %v has %v", loose, got, wire, want)
		}
	}
}
