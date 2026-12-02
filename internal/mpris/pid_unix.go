//go:build linux || freebsd || openbsd || netbsd

package mpris

import "os"

func getPID() int {
	return os.Getpid()
}
