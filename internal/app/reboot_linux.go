//go:build linux

package app

import (
	"errors"
	"os/exec"
)

func rebootSystem() error {
	for _, path := range []string{"/sbin/reboot", "/bin/reboot", "/usr/sbin/reboot", "/usr/bin/reboot"} {
		if _, err := exec.LookPath(path); err == nil {
			return exec.Command(path).Run()
		}
	}
	if path, err := exec.LookPath("reboot"); err == nil {
		return exec.Command(path).Run()
	}
	return errors.New("reboot: no reboot binary found")
}
