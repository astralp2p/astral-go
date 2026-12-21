// Package vfs holds the wire surface of the vfs module: the entry, info and ref
// types, the three actions, the owner role, the error values, the operation names, the
// VFS name rules and the canonical directory encoder (VFS 6, sections 4, 5, 7 and 8).
//
// An identity can hold several VFSes, told apart by name. Every op that takes
// vfs also takes an optional name; an op that sends no name acts on the VFS
// named DefaultName.
package vfs

const (
	ModuleName = "vfs"

	MethodLs       = "vfs.ls"
	MethodStat     = "vfs.stat"
	MethodStatfs   = "vfs.statfs"
	MethodRead     = "vfs.read"
	MethodWrite    = "vfs.write"
	MethodMkdir    = "vfs.mkdir"
	MethodMove     = "vfs.move"
	MethodRemove   = "vfs.remove"
	MethodTouch    = "vfs.touch"
	MethodChtimes  = "vfs.chtimes"
	MethodVolumes  = "vfs.volumes"
	MethodCreate   = "vfs.create"
	MethodSetQuota = "vfs.set_quota"

	MethodSetEvaluator = "vfs.set_evaluator"

	// MethodSetIdentityQuota sets the caps of one identity over all its
	// VFSes. It takes no name.
	MethodSetIdentityQuota = "vfs.set_identity_quota"

	// MethodAuthorize is the default op of a VFS evaluator, which an app
	// serves for its own VFS and the node for the node's VFS. Each named VFS
	// has its own evaluator. An evaluator endpoint is
	// astral://<identity-or-alias>:<op>. Every vfs op asks it once, about its
	// caller, after the node's own rules refuse the caller. The evaluator
	// reads one mod.vfs.read_action or mod.vfs.write_action, which carries the
	// name of the VFS, and answers ack to allow; any other answer refuses.
	MethodAuthorize = "vfs.authorize"
)
