package mesh

import (
	"context"
	"encoding/base64"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

func remoteReply(h *harness, from uint32, reqID uint32, am *pb.AdminMessage) {
	h.t.Helper()
	payload, err := proto.Marshal(am)
	if err != nil {
		h.t.Fatal(err)
	}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: from, To: testSelfNum, Id: reqID + 1000,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_ADMIN_APP, RequestId: reqID, Payload: payload,
		}},
	}}}
}

func remoteRoutingAck(h *harness, from uint32, reqID uint32) {
	h.t.Helper()
	payload, err := proto.Marshal(&pb.Routing{})
	if err != nil {
		h.t.Fatal(err)
	}
	h.tr.recv <- &pb.FromRadio{PayloadVariant: &pb.FromRadio_Packet{Packet: &pb.MeshPacket{
		From: from, To: testSelfNum, Id: reqID + 2000,
		PayloadVariant: &pb.MeshPacket_Decoded{Decoded: &pb.Data{
			Portnum: pb.PortNum_ROUTING_APP, RequestId: reqID, Payload: payload,
		}},
	}}}
}

func TestRemoteNodeSettingsReadUpdateAction(t *testing.T) {
	h := newHarness(t)
	h.start()
	h.completeConfig()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Fetch owner section: request is PKI-encrypted admin packet addressed to Alice.
	done := make(chan NodeSettingsInfo, 1)
	errCh := make(chan error, 1)
	go func() {
		info, err := h.c.RemoteNodeSettings(ctx, testAliceNum, "owner", false)
		if err != nil {
			errCh <- err
			return
		}
		done <- info
	}()
	req := h.next().GetPacket()
	if req == nil || req.GetTo() != testAliceNum || !req.GetPkiEncrypted() || req.GetChannel() != 0 ||
		req.GetDecoded().GetPortnum() != pb.PortNum_ADMIN_APP || !req.GetDecoded().GetWantResponse() {
		t.Fatalf("remote owner request = %+v", req)
	}
	var getOwner pb.AdminMessage
	if err := proto.Unmarshal(req.GetDecoded().GetPayload(), &getOwner); err != nil || !getOwner.GetGetOwnerRequest() {
		t.Fatalf("remote owner request payload = %+v err=%v", &getOwner, err)
	}
	remoteReply(h, testAliceNum, req.GetId(), &pb.AdminMessage{
		SessionPasskey: []byte{1, 2, 3, 4, 5, 6, 7, 8},
		PayloadVariant: &pb.AdminMessage_GetOwnerResponse{GetOwnerResponse: &pb.User{LongName: "Alice Base", ShortName: "ALIC"}},
	})
	select {
	case err := <-errCh:
		t.Fatalf("RemoteNodeSettings owner: %v", err)
	case info := <-done:
		if info.NodeNum != testAliceNum || len(info.Sections) != 1 || info.Sections[0].ID != "owner" {
			t.Fatalf("remote owner info = %+v", info)
		}
		if got := info.Sections[0].Fields[0].Value; got != "Alice Base" {
			t.Fatalf("owner long_name = %v, want Alice Base", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for remote owner settings")
	}

	// Update owner using cached remote session passkey.
	upd := make(chan NodeSettingsInfo, 1)
	updErr := make(chan error, 1)
	go func() {
		info, err := h.c.UpdateRemoteNodeSettings(ctx, testAliceNum, "owner", map[string]any{"long_name": "Alice Ridge"})
		if err != nil {
			updErr <- err
			return
		}
		upd <- info
	}()
	setReq := h.next().GetPacket()
	if setReq == nil || setReq.GetTo() != testAliceNum || !setReq.GetPkiEncrypted() || setReq.GetDecoded().GetPortnum() != pb.PortNum_ADMIN_APP {
		t.Fatalf("remote owner update packet = %+v", setReq)
	}
	var setOwner pb.AdminMessage
	if err := proto.Unmarshal(setReq.GetDecoded().GetPayload(), &setOwner); err != nil {
		t.Fatalf("unmarshal set_owner: %v", err)
	}
	if string(setOwner.GetSessionPasskey()) != string([]byte{1, 2, 3, 4, 5, 6, 7, 8}) || setOwner.GetSetOwner().GetLongName() != "Alice Ridge" {
		t.Fatalf("remote set_owner = %+v", &setOwner)
	}
	remoteRoutingAck(h, testAliceNum, setReq.GetId())
	select {
	case err := <-updErr:
		t.Fatalf("UpdateRemoteNodeSettings: %v", err)
	case info := <-upd:
		if got := info.Sections[0].Fields[0].Value; got != "Alice Ridge" {
			t.Fatalf("updated remote long_name = %v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for remote owner update")
	}

	// Remote reboot action uses the cached passkey and waits for ACK.
	actDone := make(chan error, 1)
	go func() { actDone <- h.c.RunRemoteNodeAction(ctx, testAliceNum, "reboot") }()
	actReq := h.next().GetPacket()
	if actReq == nil || actReq.GetTo() != testAliceNum || !actReq.GetPkiEncrypted() {
		t.Fatalf("remote reboot packet = %+v", actReq)
	}
	var reboot pb.AdminMessage
	if err := proto.Unmarshal(actReq.GetDecoded().GetPayload(), &reboot); err != nil {
		t.Fatalf("unmarshal reboot: %v", err)
	}
	if reboot.GetRebootSeconds() == 0 || len(reboot.GetSessionPasskey()) != 8 {
		t.Fatalf("remote reboot payload = %+v", &reboot)
	}
	remoteRoutingAck(h, testAliceNum, actReq.GetId())
	select {
	case err := <-actDone:
		if err != nil {
			t.Fatalf("RunRemoteNodeAction: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for remote action")
	}
}

func TestSecurityAdminKeyFields(t *testing.T) {
	origKey := make([]byte, 32)
	for i := range origKey {
		origKey[i] = byte(i + 1)
	}
	newKey := make([]byte, 32)
	for i := range newKey {
		newKey[i] = byte(200 - i)
	}
	sec := &pb.Config_SecurityConfig{
		PublicKey: append([]byte(nil), origKey...),
		AdminKey:  [][]byte{append([]byte(nil), origKey...)},
	}
	err := applySecurityValues(sec, map[string]any{
		"admin_key_1": "base64:" + base64.StdEncoding.EncodeToString(newKey),
		"admin_key_2": "",
		"admin_key_3": "",
	})
	if err != nil {
		t.Fatalf("applySecurityValues: %v", err)
	}
	if len(sec.AdminKey) != 1 || len(sec.AdminKey[0]) != 32 || sec.AdminKey[0][0] != newKey[0] || sec.AdminKey[0][31] != newKey[31] {
		t.Fatalf("admin keys = %+v", sec.AdminKey)
	}
	if err := applySecurityValues(sec, map[string]any{"admin_key_1": "not-base64"}); err == nil {
		t.Fatal("invalid base64 admin key should be rejected")
	}
	if err := applySecurityValues(sec, map[string]any{"admin_key_1": base64.StdEncoding.EncodeToString([]byte{1, 2, 3})}); err == nil {
		t.Fatal("short admin key should be rejected")
	}
}
