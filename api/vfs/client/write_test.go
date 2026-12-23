package vfs

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"testing/iotest"

	"github.com/astralp2p/astral-go/api/objects"
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/routing"
)

type writeArgs struct {
	VFS  *astral.Identity
	Name *string
	Path string
}

func clientForWrite(t *testing.T, handler func(ch *channel.Channel, args writeArgs) error) *Client {
	t.Helper()
	ops := routing.NewOpRouter()
	op, err := routing.NewOp(func(_ *astral.Context, q *routing.IncomingQuery, args writeArgs) error {
		ch := q.Accept()
		defer ch.Close()
		return handler(ch, args)
	})
	if err != nil {
		t.Fatal(err)
	}
	// note: the literal is spelled out, so a wrong MethodWrite fails here.
	if err = ops.AddOp("vfs.write", op); err != nil {
		t.Fatal(err)
	}
	id := astral.GenerateIdentity()
	return New(id, astrald.New(&localRouter{inner: ops, id: id}))
}

// receiveWrite acks and reads the stream as astrald does. It reports the
// content and whether a commit message ended it.
func receiveWrite(ch *channel.Channel) (content []byte, committed bool, err error) {
	if err = ch.Send(&astral.Ack{}); err != nil {
		return
	}
	err = ch.Switch(
		func(b *astral.Blob) error {
			content = append(content, *b...)
			return nil
		},
		func(*objects.CommitMsg) error {
			committed = true
			return channel.ErrBreak
		},
	)
	return
}

// Write sends the arguments the op takes and all the content, and returns the
// entry. No content makes an empty file.
func TestWriteSendsContentAndReturnsEntry(t *testing.T) {
	for _, size := range []int{0, 5, writeBlobSize + 5} {
		vfsID := astral.GenerateIdentity()
		want := bytes.Repeat([]byte("x"), size)
		var got []byte
		var args writeArgs
		c := clientForWrite(t, func(ch *channel.Channel, a writeArgs) error {
			content, committed, err := receiveWrite(ch)
			if err != nil || !committed {
				return err
			}
			got, args = content, a
			return ch.Send(&vfs.Entry{Name: "x", ID: astral.ObjectID{Size: uint64(len(content))}})
		})

		// note: this reader returns its last bytes together with io.EOF.
		r := iotest.DataErrReader(bytes.NewReader(want))
		entry, err := c.WithName("docs").Write(astral.NewContext(nil), vfsID, "/a/x", r)
		if err != nil {
			t.Fatalf("%d bytes: Write: %v", size, err)
		}
		if entry.Name != "x" || entry.ID.Size != uint64(size) || !bytes.Equal(got, want) {
			t.Fatalf("%d bytes: entry %+v, node got %d bytes", size, entry, len(got))
		}
		if !args.VFS.IsEqual(vfsID) || args.Name == nil || *args.Name != "docs" || args.Path != "/a/x" {
			t.Fatalf("%d bytes: sent %+v; want vfs, name=docs, path=/a/x", size, args)
		}
	}
}

// The node's error comes back whether the node refuses at once, cuts the
// stream while the content is being sent, or refuses the commit.
func TestWriteReturnsTheNodesError(t *testing.T) {
	refusal := astral.NewError(vfs.ErrQuotaExceeded.Error())
	cases := map[string]func(ch *channel.Channel, _ writeArgs) error{
		"at once": func(ch *channel.Channel, _ writeArgs) error {
			return ch.Send(refusal)
		},
		"mid-stream": func(ch *channel.Channel, _ writeArgs) error {
			if err := ch.Send(&astral.Ack{}); err != nil {
				return err
			}
			if _, err := ch.Receive(); err != nil {
				return err
			}
			return ch.Send(refusal)
		},
		"at commit": func(ch *channel.Channel, _ writeArgs) error {
			if _, _, err := receiveWrite(ch); err != nil {
				return err
			}
			return ch.Send(refusal)
		},
	}
	for name, handler := range cases {
		t.Run(name, func(t *testing.T) {
			content := bytes.NewReader(make([]byte, 8*writeBlobSize))
			entry, err := clientForWrite(t, handler).Write(astral.NewContext(nil), astral.GenerateIdentity(), "/a", content)
			if entry != nil || err == nil || err.Error() != refusal.Error() {
				t.Fatalf("Write = %v, %v; want %v", entry, err, refusal)
			}
		})
	}
}

// A reader that fails partway returns its error and sends no commit message.
func TestWriteSendsNoCommitWhenTheReaderFails(t *testing.T) {
	type result struct {
		content   []byte
		committed bool
	}
	ended := make(chan result, 1)
	c := clientForWrite(t, func(ch *channel.Channel, _ writeArgs) error {
		content, committed, err := receiveWrite(ch)
		ended <- result{content, committed}
		return err
	})

	broken := errors.New("disk gone")
	r := io.MultiReader(bytes.NewReader([]byte("half")), iotest.ErrReader(broken))
	entry, err := c.Write(astral.NewContext(nil), astral.GenerateIdentity(), "/a", r)
	if entry != nil || !errors.Is(err, broken) {
		t.Fatalf("Write = %v, %v; want %v", entry, err, broken)
	}
	if got := <-ended; string(got.content) != "half" || got.committed {
		t.Fatalf("node got %q, committed=%v; want the first half and no commit", got.content, got.committed)
	}
}

// A cancelled context ends a Write whose node never answers the commit.
func TestWriteEndsWithItsContext(t *testing.T) {
	std, cancel := context.WithCancel(context.Background())
	c := clientForWrite(t, func(ch *channel.Channel, _ writeArgs) error {
		if _, _, err := receiveWrite(ch); err != nil {
			return err
		}
		cancel()
		_, err := ch.Receive() // blocks until the client closes its side
		return err
	})

	_, err := c.Write(astral.NewContext(std), astral.GenerateIdentity(), "/a", bytes.NewReader([]byte("x")))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Write = %v; want %v", err, context.Canceled)
	}
}
