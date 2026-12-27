package vfs

import (
	"context"
	"io"

	"github.com/astralp2p/astral-go/api/objects"
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/sig"
)

// writeBlobSize is the most content one blob of Write carries.
const writeBlobSize = 64 * 1024

// Write stores the content of r as the file at path in the VFS of vfsID and
// the client's name, and returns its entry. It creates the file or replaces
// it. When r fails, Write returns the error of r and the target changes
// nothing. When the target cuts the stream, Write returns the target's error.
func (client *Client) Write(ctx *astral.Context, vfsID *astral.Identity, path string, r io.Reader) (*vfs.Entry, error) {
	args := client.vfsArgs(vfsID)
	args["path"] = path

	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodWrite, args)
	if err != nil {
		return nil, err
	}
	defer ch.Close()
	defer context.AfterFunc(ctx, func() { _ = ch.Close() })()

	err = ch.Switch(channel.ExpectAck, channel.PassErrors, channel.FailOnEOF())
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case err != nil:
		return nil, err
	}

	// why: the target can refuse the content while it is still being sent. The
	// answer is read meanwhile, so the refusal is not lost as a broken pipe.
	var entry *vfs.Entry
	answered := make(chan error, 1)
	go func() {
		answered <- ch.Switch(channel.Expect(&entry), channel.PassErrors, channel.FailOnEOF())
	}()

	if err = sendContent(ch, r); err != nil {
		return nil, err
	}

	err = sig.RecvErr(ctx, answered)
	switch {
	case err == nil:
		return entry, nil
	case ctx.Err() != nil:
		return nil, ctx.Err()
	}
	return nil, err
}

// sendContent sends the content of r as blobs, then the commit message. It
// returns an error of r only: when a send fails, the target stopped reading
// and its answer says why.
func sendContent(ch *channel.Channel, r io.Reader) error {
	buf := make([]byte, writeBlobSize)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			blob := astral.Blob(buf[:n])
			if ch.Send(&blob) != nil {
				return nil
			}
		}
		if err == io.EOF {
			_ = ch.Send(&objects.CommitMsg{})
			return nil
		}
		if err != nil {
			return err
		}
	}
}
