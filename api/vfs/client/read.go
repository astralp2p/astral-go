package vfs

import (
	"context"
	"io"

	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/query"
)

// Read returns the content of the file at path in the VFS of vfsID, at most
// limit bytes. A limit of 0 reads to the end. The target answers raw bytes,
// so a refusal, a missing file and a folder all return the rejection of the
// query.
func (client *Client) Read(ctx *astral.Context, vfsID *astral.Identity, path string, limit uint64) ([]byte, error) {
	conn, err := client.astral.WithTarget(client.targetID).Query(ctx, vfs.MethodRead, query.Args{
		"vfs":   vfsID.String(),
		"path":  path,
		"limit": limit,
	})
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	// why: a read has no deadline of its own, so a target that stops sending
	// would hold the call past ctx.
	defer context.AfterFunc(ctx, func() { _ = conn.Close() })()

	data, err := io.ReadAll(conn)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return data, err
}
