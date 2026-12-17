//go:build !linux

package app

import "errors"

func setSystemClock(int64) error { return errors.New("not supported on this platform") }
