package user

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/routing"
)

// readArgs mirrors the arguments the sync ticket gives
// user.read_swarm_state_entry. Without an id the op runs its batch mode.
type readArgs struct {
	ID       *astral.ObjectID
	Unparsed bool
	In       string
	Out      string
}

// answer is one call of got.
type answer struct {
	entry astral.Object
	err   error
}

func collectAnswers(got *[]answer) func(astral.Object, error) {
	return func(entry astral.Object, err error) {
		*got = append(*got, answer{entry, err})
	}
}

// The client names the entry in the id argument and returns the one answer: an
// entry, an entry this process cannot decode, or the error of the target. A
// stream that ends before the answer, and an answer larger than the ID says, are
// an unexpected end.
func TestReadClientReadsOneEntry(t *testing.T) {
	known := astral.NewString8("entry")
	unknown := astral.NewUnparsedObject("test.unknown_entry", []byte{1, 2, 3})
	// why malformed: a string8 of length 9 with one byte.
	malformed := astral.NewUnparsedObject(known.ObjectType(), []byte{9, 1})
	refused := objectID(t, astral.NewString8("refused"))
	large := objectID(t, astral.NewString8("large"))
	cut := objectID(t, astral.NewString8("cut"))
	c := clientForOp(t, "user.read_swarm_state_entry", func(_ *astral.Context, q *routing.IncomingQuery, args readArgs) error {
		ch := q.Accept()
		defer ch.Close()
		switch {
		case args.ID.IsEqual(objectID(t, known)):
			return ch.Send(known)
		case args.ID.IsEqual(objectID(t, unknown)):
			return ch.Send(unknown)
		case args.ID.IsEqual(objectID(t, malformed)):
			return ch.Send(malformed)
		case args.ID.IsEqual(large):
			_ = ch.Send(astral.NewUnparsedObject("test.large", make([]byte, 1<<20)))
			return nil
		case args.ID.IsEqual(refused):
			return ch.Send(auth.ErrNotPermitted)
		}
		return nil
	})
	ctx := astral.NewContext(nil)

	for _, want := range []astral.Object{known, unknown, malformed} {
		got, err := c.ReadSwarmStateEntry(ctx, objectID(t, want))
		if err != nil || !objectID(t, got).IsEqual(objectID(t, want)) {
			t.Errorf("read %v = %#v, %v; want the entry", want.ObjectType(), got, err)
		}
	}
	if got, err := c.ReadSwarmStateEntry(ctx, refused); got != nil || !errors.Is(err, auth.ErrNotPermitted) {
		t.Errorf("a refused read = %#v, %v; want %v", got, err, auth.ErrNotPermitted)
	}
	for name, id := range map[string]*astral.ObjectID{"cut": cut, "large": large} {
		if got, err := c.ReadSwarmStateEntry(ctx, id); got != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("a %v answer = %v, %v; want %v", name, got, err, io.ErrUnexpectedEOF)
		}
	}

	big := astral.NewUnparsedObject("test.big_entry", make([]byte, 64<<10))
	c = clientForOp(t, "user.read_swarm_state_entry", func(_ *astral.Context, q *routing.IncomingQuery, _ readArgs) error {
		ch := q.Accept()
		defer ch.Close()
		return ch.Send(big)
	})
	if got, err := c.ReadSwarmStateEntry(ctx, objectID(t, big)); err != nil || !objectID(t, got).IsEqual(objectID(t, big)) {
		t.Errorf("read an entry of 64 KiB = %v, %v; want the entry", got, err)
	}
}

// The client sends the IDs as a batch, with no id argument and ended by eos,
// and reads one answer per ID in order: an entry, an entry of a type this
// process has no blueprint for, and the error the target answered for an ID it
// does not hold. Three IDs over an in-process pipe also prove the client reads
// the answers while it still sends IDs.
func TestReadClientBatchEncoding(t *testing.T) {
	known := astral.NewString8("entry")
	unknown := astral.NewUnparsedObject("test.unknown_entry", []byte{1, 2, 3})
	missing := objectID(t, astral.NewString8("missing"))
	entries := map[string]astral.Object{
		objectID(t, known).String():   known,
		objectID(t, unknown).String(): unknown,
	}
	ids := []*astral.ObjectID{objectID(t, known), objectID(t, unknown), missing}

	batchMode := make(chan bool, 1)
	var received []*astral.ObjectID
	c := clientForOp(t, "user.read_swarm_state_entry", func(_ *astral.Context, q *routing.IncomingQuery, args readArgs) error {
		batchMode <- args.ID == nil

		ch := q.Accept()
		defer ch.Close()

		return channel.Batch(ch, func(id *astral.ObjectID) astral.Object {
			received = append(received, id)
			if e, ok := entries[id.String()]; ok {
				return e
			}
			return astral.NewError("entry not found")
		})
	})

	var got []answer
	if err := c.ReadSwarmStateEntries(astral.NewContext(nil), ids, collectAnswers(&got)); err != nil {
		t.Fatalf("ReadSwarmStateEntries: %v; want nil after the target's eos", err)
	}

	if !<-batchMode {
		t.Fatal("op bound an id; want batch mode")
	}
	if len(received) != len(ids) {
		t.Fatalf("op received %d IDs; want %d", len(received), len(ids))
	}
	for i := range ids {
		if !received[i].IsEqual(ids[i]) {
			t.Fatalf("op received ID %d as %v; want %v", i, received[i], ids[i])
		}
	}

	if len(got) != 3 {
		t.Fatalf("got %d answers; want 3", len(got))
	}
	if s, ok := got[0].entry.(*astral.String8); !ok || got[0].err != nil || *s != *known {
		t.Errorf("answer 0 = %#v, %v; want %v", got[0].entry, got[0].err, known)
	}
	if u, ok := got[1].entry.(*astral.UnparsedObject); !ok || got[1].err != nil ||
		u.Type != unknown.Type || !bytes.Equal(u.Payload, unknown.Payload) {
		t.Errorf("answer 1 = %#v, %v; want the unparsed entry", got[1].entry, got[1].err)
	}
	if got[2].entry != nil || got[2].err == nil || got[2].err.Error() != "entry not found" {
		t.Errorf("answer 2 = %#v, %v; want the target's error", got[2].entry, got[2].err)
	}
}

// A refusal is the target's only answer: got sees it, and the call returns it
// rather than a bare unexpected end of stream.
func TestReadClientReturnsTheRefusal(t *testing.T) {
	c := clientForOp(t, "user.read_swarm_state_entry", func(_ *astral.Context, q *routing.IncomingQuery, _ readArgs) error {
		ch := q.Accept()
		defer ch.Close()
		return ch.Send(auth.ErrNotPermitted)
	})

	var got []answer
	ids := []*astral.ObjectID{objectID(t, astral.NewString8("entry"))}
	err := c.ReadSwarmStateEntries(astral.NewContext(nil), ids, collectAnswers(&got))

	var msg *astral.ErrorMessage
	if !errors.As(err, &msg) || err.Error() != auth.ErrNotPermitted.Error() {
		t.Fatalf("got %v; want %q", err, auth.ErrNotPermitted)
	}
	if len(got) != 1 || got[0].err == nil {
		t.Fatalf("got %d answers; want the refusal once", len(got))
	}
}

// The target answers the first ID and closes the stream before its eos: got
// sees that answer, and the call says the batch was cut rather than whole.
func TestReadClientReportsACutBatch(t *testing.T) {
	entry := astral.NewString8("entry a")
	ids := []*astral.ObjectID{objectID(t, entry), objectID(t, astral.NewString8("entry b"))}
	c := clientForOp(t, "user.read_swarm_state_entry", func(_ *astral.Context, q *routing.IncomingQuery, _ readArgs) error {
		ch := q.Accept()
		defer ch.Close()
		if _, err := ch.Receive(); err != nil {
			return err
		}
		return ch.Send(entry)
	})

	var got []answer
	err := c.ReadSwarmStateEntries(astral.NewContext(nil), ids, collectAnswers(&got))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("err = %v; want %v", err, io.ErrUnexpectedEOF)
	}
	if len(got) != 1 || got[0].err != nil {
		t.Fatalf("got %d answers; want the first entry once", len(got))
	}
	if s, ok := got[0].entry.(*astral.String8); !ok || *s != *entry {
		t.Fatalf("answer 0 = %#v; want %v", got[0].entry, entry)
	}
}
