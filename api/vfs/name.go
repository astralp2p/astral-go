package vfs

import (
	"strings"
	"unicode/utf8"
)

// MaxNameLen is the longest name in bytes.
const MaxNameLen = 255

// DefaultName is the name of the VFS that an op acts on when it names none.
const DefaultName = "default"

// ValidateName reports a name that breaks the rules of VFS 6, section 3. The
// error is ErrInvalidPath.
//
// A name is valid UTF-8 of 1 to 255 bytes. It contains no '/' and no NUL byte,
// and it is not "." and not "..".
func ValidateName(name string) error {
	if !isValidName(name) {
		return ErrInvalidPath
	}

	return nil
}

// ValidateVFSName reports a VFS name that breaks the rules of an entry name,
// the rules of ValidateName. The error is ErrInvalidName.
//
// An empty VFS name is invalid. An op that sends no name acts on DefaultName.
func ValidateVFSName(name string) error {
	if !isValidName(name) {
		return ErrInvalidName
	}

	return nil
}

// isValidName reports whether a name keeps the rules of VFS 6, section 3.
func isValidName(name string) bool {
	switch {
	case len(name) == 0, len(name) > MaxNameLen:
		return false
	case name == ".", name == "..":
		return false
	case strings.ContainsAny(name, "/\x00"):
		return false
	case !utf8.ValidString(name):
		return false
	}

	return true
}
