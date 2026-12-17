// Package transport carries the Meshtastic phone API between this
// application and a radio node. The same interface is implemented by a
// BLE transport (Linux/BlueZ) and a deterministic mock node used for
// development and tests.
package transport

import (
	"context"
	"errors"
	"time"

	pb "meshthing/internal/pb"
)

// ErrUnsupported is returned when BLE is used on a platform without BlueZ.
var ErrUnsupported = errors.New("transport: BLE is only supported on Linux with BlueZ")

// Transport is an established, bidirectional connection to a Meshtastic node.
// Send serializes and writes a ToRadio message; Recv yields decoded FromRadio
// messages and is closed when the link goes away.
type Transport interface {
	Send(msg *pb.ToRadio) error
	Recv() <-chan *pb.FromRadio
	Close() error
}

// DeviceInfo describes a BLE peripheral found while scanning.
type DeviceInfo struct {
	Address    string `json:"address"`
	Name       string `json:"name"`
	RSSI       int16  `json:"rssi"`
	Meshtastic bool   `json:"meshtastic"`
}

// BLEOptions configures a direct BLE connection.
type BLEOptions struct {
	AdapterID string // BlueZ adapter, defaults to hci0
	Address   string // peripheral MAC address
	Pin       string // pairing passkey / PIN, defaults to 123456
	LocalName string // local name for the BlueZ agent, cosmetic
}

// ScanTimeout is the default BLE scan duration.
const ScanTimeout = 8 * time.Second

// Dial opens a BLE connection to a Meshtastic node and returns a Transport
// that is ready to exchange phone API messages.
type DialFunc func(ctx context.Context, opts BLEOptions) (Transport, error)

// ScanFunc scans for Meshtastic BLE peripherals.
type ScanFunc func(ctx context.Context, adapterID string, timeout time.Duration) ([]DeviceInfo, error)

var (
	Dial DialFunc = func(context.Context, BLEOptions) (Transport, error) {
		return nil, ErrUnsupported
	}
	ScanBLE ScanFunc = func(context.Context, string, time.Duration) ([]DeviceInfo, error) {
		return nil, ErrUnsupported
	}
	// Forget removes the Bluetooth pairing/bond for a device (if supported).
	Forget func(adapterID, address string) error = func(string, string) error {
		return ErrUnsupported
	}
)
