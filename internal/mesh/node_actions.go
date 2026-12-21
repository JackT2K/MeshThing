package mesh

import (
	"context"
	"errors"
	"fmt"

	pb "meshthing/internal/pb"
)

// RunNodeAction sends a one-shot admin action to the connected node.
// Supported actions: reboot, shutdown, reset_config, reset_nodedb, factory_reset.
func (c *Client) RunNodeAction(ctx context.Context, action string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	var build func(passkey []byte) *pb.AdminMessage
	switch action {
	case "reboot":
		build = func(p []byte) *pb.AdminMessage {
			return &pb.AdminMessage{SessionPasskey: p, PayloadVariant: &pb.AdminMessage_RebootSeconds{RebootSeconds: 5}}
		}
	case "shutdown":
		build = func(p []byte) *pb.AdminMessage {
			return &pb.AdminMessage{SessionPasskey: p, PayloadVariant: &pb.AdminMessage_ShutdownSeconds{ShutdownSeconds: 5}}
		}
	case "reset_config":
		build = func(p []byte) *pb.AdminMessage {
			return &pb.AdminMessage{SessionPasskey: p, PayloadVariant: &pb.AdminMessage_FactoryResetConfig{FactoryResetConfig: 1}}
		}
	case "reset_nodedb":
		build = func(p []byte) *pb.AdminMessage {
			return &pb.AdminMessage{SessionPasskey: p, PayloadVariant: &pb.AdminMessage_NodedbReset{NodedbReset: true}}
		}
	case "factory_reset":
		build = func(p []byte) *pb.AdminMessage {
			return &pb.AdminMessage{SessionPasskey: p, PayloadVariant: &pb.AdminMessage_FactoryResetDevice{FactoryResetDevice: 1}}
		}
	default:
		return fmt.Errorf("unknown node action %q", action)
	}
	_, err := c.applyAdmin(ctx, build)
	if err != nil {
		if errors.Is(err, errAdminNoAck) {
			// The node may reboot or drop BLE before it can acknowledge.
			return nil
		}
		return err
	}
	return nil
}
