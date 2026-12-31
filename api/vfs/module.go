// Package vfs holds the wire surface of the vfs module: the entry, info and ref
// types, the three actions, the owner role, the error values, the operation names, the
// VFS name rules and the canonical directory encoder (VFS 6, sections 4, 5, 7 and 8).
//
// An identity can hold several VFSes, told apart by name. Every op that acts
// on one VFS takes vfs and an optional name; an op that sends no name acts on
// the VFS named DefaultName. The limits belong to the identity and cover all
// its VFSes, so vfs.set_quota takes vfs and no name.
package vfs

const (
	ModuleName = "vfs"

	MethodLs      = "vfs.ls"
	MethodStat    = "vfs.stat"
	MethodStatfs  = "vfs.statfs"
	MethodRead    = "vfs.read"
	MethodWrite   = "vfs.write"
	MethodMkdir   = "vfs.mkdir"
	MethodMove    = "vfs.move"
	MethodRemove  = "vfs.remove"
	MethodTouch   = "vfs.touch"
	MethodChtimes = "vfs.chtimes"
	MethodVolumes = "vfs.volumes"
	MethodCreate  = "vfs.create"

	// MethodSetQuota sets the limits of one identity, which cover all its
	// VFSes together: bytes, inodes and the number of VFSes. It takes vfs
	// and the optional bytes, inodes and vfses, and no name. An omitted
	// limit stays as it is, and 0 means no limit.
	MethodSetQuota = "vfs.set_quota"

	MethodWatch = "vfs.watch"
)
