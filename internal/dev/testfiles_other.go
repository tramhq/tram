//go:build !linux

package dev

import (
	"io/fs"
	"os"
)

func sameTestInput(a, b fs.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime() == b.ModTime()
}
