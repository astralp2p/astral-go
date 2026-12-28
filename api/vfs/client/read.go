package vfs

import (
	"context"
	"io"
	"math"

	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
)

// Read returns the content of the file at path in the VFS of vfsID and the
// client's name, from the byte at offset and at most limit bytes. A limit of 0
// reads to the end, and an offset equal to the size of the file returns no
// bytes. The target answers raw bytes, so a refusal, a missing file, a folder
// and an offset past the end all return the rejection of the query.
func (client *Client) Read(ctx *astral.Context, vfsID *astral.Identity, path string, offset, limit uint64) ([]byte, error) {
	args := client.vfsArgs(vfsID)
	args["path"], args["offset"], args["limit"] = path, offset, limit

	conn, err := client.astral.WithTarget(client.targetID).Query(ctx, vfs.MethodRead, args)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	// why: a read has no deadline of its own, so a target that stops sending
	// would hold the call past ctx.
	defer context.AfterFunc(ctx, func() { _ = conn.Close() })()

	var r io.Reader = conn
	if limit > 0 { // the target may send more than it was asked for
		r = io.LimitReader(r, int64(min(limit, math.MaxInt64)))
	}
	data, err := io.ReadAll(r)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return data, err
}
