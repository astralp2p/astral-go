package vfs

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// The event bits of a watch mask. Each bit has the value of Linux inotify(7).
//
// note: a watch accepts InAccess, InCloseNowrite and InOpen, and no operation raises them.
const (
	InAccess       astral.Uint32 = 0x00000001
	InModify       astral.Uint32 = 0x00000002
	InAttrib       astral.Uint32 = 0x00000004
	InCloseWrite   astral.Uint32 = 0x00000008
	InCloseNowrite astral.Uint32 = 0x00000010
	InOpen         astral.Uint32 = 0x00000020
	InMovedFrom    astral.Uint32 = 0x00000040
	InMovedTo      astral.Uint32 = 0x00000080
	InCreate       astral.Uint32 = 0x00000100
	InDelete       astral.Uint32 = 0x00000200
	InDeleteSelf   astral.Uint32 = 0x00000400
	InMoveSelf     astral.Uint32 = 0x00000800

	InAllEvents astral.Uint32 = 0x00000fff
)

// The bits only an event carries.
const (
	InQOverflow astral.Uint32 = 0x00004000
	InIgnored   astral.Uint32 = 0x00008000
	InIsDir     astral.Uint32 = 0x40000000
)

// The flags only an AddWatch carries.
//
// note: InDontFollow and InExclUnlink are accepted and have no effect.
const (
	InOnlyDir    astral.Uint32 = 0x01000000
	InDontFollow astral.Uint32 = 0x02000000
	InExclUnlink astral.Uint32 = 0x04000000
	InMaskCreate astral.Uint32 = 0x10000000
	InMaskAdd    astral.Uint32 = 0x20000000
	InOneshot    astral.Uint32 = 0x80000000
)

// WatchEvent is one change a watch reports.
//
// WD is -1 for InQOverflow. Cookie pairs the InMovedFrom and the InMovedTo of
// one move and is 0 otherwise. Name is the child of a watched folder, and is
// empty when the event is about the watched entry itself. ID is the content of
// a file after the change, and is zero for a folder and a removed entry.
type WatchEvent struct {
	WD     astral.Int32
	Mask   astral.Uint32
	Cookie astral.Uint32
	Name   astral.String8
	ID     astral.ObjectID
}

func (WatchEvent) ObjectType() string { return "mod.vfs.watch_event" }

func (e WatchEvent) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&e).WriteTo(w)
}

func (e *WatchEvent) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(e).ReadFrom(r)
}

func (e WatchEvent) MarshalJSON() ([]byte, error) { return astral.Objectify(&e).MarshalJSON() }

func (e *WatchEvent) UnmarshalJSON(b []byte) error { return astral.Objectify(e).UnmarshalJSON(b) }

// AddWatch asks a vfs.watch query to watch the entry at Path. Mask holds event
// bits and flags.
type AddWatch struct {
	Path astral.String16
	Mask astral.Uint32
}

func (AddWatch) ObjectType() string { return "mod.vfs.add_watch" }

func (a AddWatch) WriteTo(w io.Writer) (n int64, err error) { return astral.Objectify(&a).WriteTo(w) }

func (a *AddWatch) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (a AddWatch) MarshalJSON() ([]byte, error) { return astral.Objectify(&a).MarshalJSON() }

func (a *AddWatch) UnmarshalJSON(b []byte) error { return astral.Objectify(a).UnmarshalJSON(b) }

// WatchDescriptor answers an AddWatch with the watch it added or changed.
type WatchDescriptor struct {
	WD astral.Int32
}

func (WatchDescriptor) ObjectType() string { return "mod.vfs.watch_descriptor" }

func (d WatchDescriptor) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&d).WriteTo(w)
}

func (d *WatchDescriptor) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(d).ReadFrom(r)
}

func (d WatchDescriptor) MarshalJSON() ([]byte, error) { return astral.Objectify(&d).MarshalJSON() }

func (d *WatchDescriptor) UnmarshalJSON(b []byte) error { return astral.Objectify(d).UnmarshalJSON(b) }

// RmWatch asks a vfs.watch query to remove a watch.
type RmWatch struct {
	WD astral.Int32
}

func (RmWatch) ObjectType() string { return "mod.vfs.rm_watch" }

func (r RmWatch) WriteTo(w io.Writer) (n int64, err error) { return astral.Objectify(&r).WriteTo(w) }

func (r *RmWatch) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r RmWatch) MarshalJSON() ([]byte, error) { return astral.Objectify(&r).MarshalJSON() }

func (r *RmWatch) UnmarshalJSON(b []byte) error { return astral.Objectify(r).UnmarshalJSON(b) }

func init() {
	astral.MustAdd(&WatchEvent{}, &AddWatch{}, &WatchDescriptor{}, &RmWatch{})
}
