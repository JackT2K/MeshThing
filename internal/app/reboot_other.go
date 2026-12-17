//go:build !linux

package app

import "errors"

func rebootSystem() error { return errors.New("reboot is not supported on this platform") }
