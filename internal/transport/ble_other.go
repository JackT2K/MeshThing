//go:build !linux

package transport

import (
	"context"
	"time"

	pb "meshthing/internal/pb"
)

// Mock is available everywhere; BLE is Linux-only. These stubs keep the
// daemon buildable (and usable in mock mode) on macOS/Windows for UI work.
func init() {
	Dial = func(context.Context, BLEOptions) (Transport, error) {
		return nil, ErrUnsupported
	}
	ScanBLE = func(context.Context, string, time.Duration) ([]DeviceInfo, error) {
		return nil, ErrUnsupported
	}
}

var _ = pb.ToRadio{}
