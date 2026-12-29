package sys

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/astralp2p/astral-go/api/sys"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/astrald"
)

// scriptedRouter answers every query with the same bytes and records the query.
type scriptedRouter struct {
	answer      []byte
	queryString string
}

func (r *scriptedRouter) RouteQuery(_ *astral.Context, q *astral.InFlightQuery) (astral.Conn, error) {
	r.queryString = q.QueryString.String()
	return scriptedConn{Reader: bytes.NewReader(r.answer)}, nil
}

func (r *scriptedRouter) GuestID() *astral.Identity { return nil }
func (r *scriptedRouter) HostID() *astral.Identity  { return nil }

type scriptedConn struct{ io.Reader }

func (scriptedConn) Write(p []byte) (int, error)      { return len(p), nil }
func (scriptedConn) Close() error                     { return nil }
func (scriptedConn) LocalIdentity() *astral.Identity  { return nil }
func (scriptedConn) RemoteIdentity() *astral.Identity { return nil }

// answering returns a client whose node answers with objects.
func answering(t *testing.T, objects ...astral.Object) (*Client, *scriptedRouter) {
	t.Helper()
	var buf bytes.Buffer
	s := channel.NewSender(&buf)
	for _, o := range objects {
		if err := s.Send(o); err != nil {
			t.Fatalf("encode %v: %v", o.ObjectType(), err)
		}
	}
	r := &scriptedRouter{answer: buf.Bytes()}
	return New(nil, astrald.New(r)), r
}

func TestBatteryReturnsTheBattery(t *testing.T) {
	client, router := answering(t, &sys.Battery{Level: 80, State: sys.BatteryCharging})

	b, err := client.Battery(astral.NewContext(nil))
	if err != nil {
		t.Fatalf("battery: %v", err)
	}
	if *b != (sys.Battery{Level: 80, State: sys.BatteryCharging}) {
		t.Fatalf("got %+v; want 80, charging", b)
	}
	if router.queryString != sys.MethodBattery {
		t.Fatalf("query %q; want %q", router.queryString, sys.MethodBattery)
	}
}

// TestBatteryTellsADeviceWithoutOne: a shell must tell a device without a battery
// from a node that does not answer.
func TestBatteryTellsADeviceWithoutOne(t *testing.T) {
	client, _ := answering(t, sys.ErrNoBattery)
	if b, err := client.Battery(astral.NewContext(nil)); b != nil || !errors.Is(err, sys.ErrNoBattery) {
		t.Fatalf("got %v, %v; want ErrNoBattery", b, err)
	}

	client, _ = answering(t)
	if b, err := client.Battery(astral.NewContext(nil)); b != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, %v; want ErrUnexpectedEOF", b, err)
	}
}

// TestDeviceKeepsAFactOfAnUnknownType: a newer node may send a fact this program
// has no type for.
func TestDeviceKeepsAFactOfAnUnknownType(t *testing.T) {
	client, router := answering(t,
		&sys.DeviceOS{OS: "linux"},
		astral.NewUnparsedObject("mod.sys.of_the_future", []byte{1, 2}),
		&sys.Battery{Level: 80, State: sys.BatteryFull},
		&astral.EOS{},
	)

	facts, err := client.Device(astral.NewContext(nil))
	if err != nil {
		t.Fatalf("device: %v", err)
	}
	var got []string
	for _, f := range facts {
		got = append(got, f.ObjectType())
	}
	if want := []string{"mod.sys.device_os", "mod.sys.of_the_future", "mod.sys.battery"}; !slices.Equal(got, want) {
		t.Fatalf("got %v; want %v", got, want)
	}
	if router.queryString != sys.MethodDevice {
		t.Fatalf("query %q; want %q", router.queryString, sys.MethodDevice)
	}
}

// TestDeviceReturnsNoPartOfAnAnswer: a refusal, and a stream cut before its eos,
// return an error and no facts.
func TestDeviceReturnsNoPartOfAnAnswer(t *testing.T) {
	client, _ := answering(t, astral.NewErrOriginNotAllowed(astral.OriginNetwork))
	if facts, err := client.Device(astral.NewContext(nil)); facts != nil || !errors.Is(err, astral.NewErrOriginNotAllowed(astral.OriginNetwork)) {
		t.Fatalf("got %v, %v; want the refusal", facts, err)
	}

	client, _ = answering(t, &sys.DeviceOS{OS: "linux"})
	if facts, err := client.Device(astral.NewContext(nil)); facts != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, %v; want ErrUnexpectedEOF", facts, err)
	}
}
