package mesh

import (
	"context"
	"strings"
	"testing"
	"time"

	pb "meshthing/internal/pb"
)

func TestNodeConfigBackupExportAndApplyTransaction(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()

	backup, err := h.c.ExportNodeConfig()
	if err != nil {
		t.Fatalf("ExportNodeConfig: %v", err)
	}
	if backup.Format != NodeConfigBackupFormat || backup.NodeNum != testSelfNum || backup.LongName != "Self Node" {
		t.Fatalf("backup header = %+v", backup)
	}
	if backup.Sections["owner"]["long_name"] != "Self Node" || backup.Sections["lora"] == nil || backup.Sections["device"] == nil {
		t.Fatalf("backup sections = %+v", backup.Sections)
	}
	if len(backup.Channels) != 2 || backup.Channels[0].Index != 0 || backup.Channels[0].Role != "primary" ||
		backup.Channels[1].Index != 1 || backup.Channels[1].Name != "Ops" {
		t.Fatalf("backup channels = %+v", backup.Channels)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- h.c.ApplyNodeConfigBackup(ctx, backup) }()

	pkt, am := adminGetRequest(t, h.next())
	if am.GetGetConfigRequest() != pb.AdminMessage_DEVICE_CONFIG {
		t.Fatalf("expected admin session request, got %v", am.GetPayloadVariant())
	}
	respondAdminConfig(t, h, pkt, "backup-key", 1_780_400_000)

	type sent struct {
		pkt *pb.MeshPacket
		am  *pb.AdminMessage
	}
	var msgs []sent
	for {
		req, msg := adminGetRequest(t, h.next())
		msgs = append(msgs, sent{req, msg})
		respondRoutingAck(t, h, req, pb.Routing_NONE)
		if msg.GetCommitEditSettings() {
			break
		}
	}
	if len(msgs) < 5 || !msgs[0].am.GetBeginEditSettings() || !msgs[len(msgs)-1].am.GetCommitEditSettings() {
		t.Fatalf("transaction messages = %d first=%v last=%v", len(msgs), msgs[0].am.GetPayloadVariant(), msgs[len(msgs)-1].am.GetPayloadVariant())
	}
	var sawOwner, sawLora, sawDevice, sawChannels int
	for _, s := range msgs {
		if string(s.am.GetSessionPasskey()) != "backup-key" {
			t.Fatalf("missing session passkey on %v", s.am.GetPayloadVariant())
		}
		if s.am.GetSetOwner() != nil {
			sawOwner++
		}
		if cfg := s.am.GetSetConfig(); cfg != nil {
			if cfg.GetLora() != nil {
				sawLora++
			}
			if cfg.GetDevice() != nil {
				sawDevice++
			}
		}
		if s.am.GetSetChannel() != nil {
			sawChannels++
		}
	}
	if sawOwner != 1 || sawLora != 1 || sawDevice != 1 || sawChannels != maxChannels {
		t.Fatalf("transaction counts owner=%d lora=%d device=%d channels=%d", sawOwner, sawLora, sawDevice, sawChannels)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("ApplyNodeConfigBackup: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for backup apply")
	}
	if b, err := h.c.ExportNodeConfig(); err != nil || !strings.Contains(b.LongName, "Self") {
		t.Fatalf("post-apply export = %+v err=%v", b, err)
	}
}
