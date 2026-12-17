//go:build linux

package app

import "golang.org/x/sys/unix"

// setSystemClock sets the Linux wall clock. It is best-effort: if the process
// lacks CAP_SYS_TIME the error is simply reported back to the caller.
func setSystemClock(unixSeconds int64) error {
	return unix.Settimeofday(&unix.Timeval{Sec: unixSeconds})
}
