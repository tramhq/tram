package dev

import (
	"io/fs"
	"os"
	"syscall"
)

// A save can restore the timestamp, length and inode. Linux also records
// a change time, which ignores reads by Go and the editor.
func sameTestInput(a, b fs.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime() == b.ModTime() &&
		a.Sys().(*syscall.Stat_t).Ctim == b.Sys().(*syscall.Stat_t).Ctim
}
