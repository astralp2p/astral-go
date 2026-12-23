package vfs

import (
	"io"
	"time"

	"github.com/astralp2p/astral-go/astral"
)

// VFS is one VFS as one caller uses it: the file operations of VFS 6, section 7. Each method checks the caller's
// access for its path first, then that the VFS exists, then the path, and returns the errors of this package.
type VFS interface {
	Ls(ctx *astral.Context, path string) ([]*Entry, error)
	Stat(ctx *astral.Context, path string) (*Entry, error)
	Statfs(ctx *astral.Context) (*Info, error)
	// Read returns at most limit bytes of the file from offset; a limit of 0 reads to the end.
	Read(ctx *astral.Context, path string, offset, limit uint64) (io.ReadCloser, error)
	// Write opens the file at path for new content; nothing changes until Commit.
	Write(ctx *astral.Context, path string) (FileWriter, error)
	Mkdir(ctx *astral.Context, path string) error
	Move(ctx *astral.Context, from, to string) (*Entry, error)
	Remove(ctx *astral.Context, path string, recursive bool) error
	// Chtimes sets the ModTime of the entry at path to modTime; vfs.touch passes the node's time, vfs.chtimes its time argument.
	Chtimes(ctx *astral.Context, path string, modTime time.Time) (*Entry, error)
}

// FileWriter takes the content of one file. Commit records the file and returns its entry. Discard drops the
// content; after Commit it does nothing. A write past the byte limit of the VFS's identity fails with ErrQuotaExceeded.
type FileWriter interface {
	io.Writer
	Commit() (*Entry, error)
	Discard() error
}
