package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"meshthing/internal/mesh"
	"meshthing/internal/transport"
)

// AdminSetupInfo describes the currently connected radio for the setup wizard.
type AdminSetupInfo struct {
	Address   string `json:"address"`
	PublicKey string `json:"public_key"`
	LongName  string `json:"long_name,omitempty"`
	ShortName string `json:"short_name,omitempty"`
}

// AdminSetupResult reports the outcome of authorizing the current radio on
// another node.
type AdminSetupResult struct {
	OriginalAddress string `json:"original_address"`
	TargetAddress   string `json:"target_address"`
	TargetName      string `json:"target_name,omitempty"`
	PublicKey       string `json:"public_key"`
	Added           bool   `json:"added"`
	Already         bool   `json:"already"`
	Message         string `json:"message"`
}

func (a *App) switchSession(address, pin string, persist bool) {
	address = strings.ToUpper(strings.TrimSpace(address))
	pin = strings.TrimSpace(pin)
	if pin == "" {
		pin = a.cfg.Pin
	}
	a.mu.Lock()
	a.target = address
	a.pin = pin
	a.paused = false
	cancel := a.cancel
	if a.link == "error" {
		a.link = "connecting"
		a.linkErr = ""
	}
	a.mu.Unlock()
	if persist {
		if address == "" {
			a.persistState("", "")
		} else {
			a.persistState(address, pin)
		}
	}
	if cancel != nil {
		cancel()
	}
	a.wakeup()
	a.notify()
}

func (a *App) waitForSetupReady(ctx context.Context, address string, timeout time.Duration) (*mesh.Client, error) {
	deadline := time.Now().Add(timeout)
	var lastErr string
	for {
		if ctx != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		a.mu.Lock()
		target := a.target
		link := a.link
		linkErr := a.linkErr
		client := a.client
		a.mu.Unlock()
		if target != address {
			return nil, errors.New("connection target changed during setup")
		}
		if client != nil && link == "ready" && client.Ready() {
			return client, nil
		}
		if link == "error" && linkErr != "" {
			lastErr = linkErr
		}
		if time.Now().After(deadline) {
			if lastErr != "" {
				return nil, fmt.Errorf("could not connect to %s: %s", address, lastErr)
			}
			return nil, fmt.Errorf("timed out connecting to %s", address)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// AdminSetupInfo returns the current saved BLE address and radio public key.
func (a *App) AdminSetupInfo() (AdminSetupInfo, error) {
	if a.cfg.Mock {
		return AdminSetupInfo{}, errors.New("admin setup requires Bluetooth mode")
	}
	a.mu.Lock()
	target := a.target
	client := a.client
	a.mu.Unlock()
	if target == "" {
		return AdminSetupInfo{}, errors.New("connect the current radio first")
	}
	if client == nil {
		return AdminSetupInfo{}, mesh.ErrNotReady
	}
	pub := client.SecurityPublicKey()
	info := AdminSetupInfo{Address: target, PublicKey: pub}
	snap := client.Snapshot()
	for _, n := range snap.Nodes {
		if n.IsSelf {
			info.LongName = n.LongName
			info.ShortName = n.ShortName
			break
		}
	}
	return info, nil
}

// AdminSetupScan temporarily disconnects the current radio, scans for nearby
// BLE Meshtastic nodes, then reconnects the original radio.
func (a *App) AdminSetupScan(ctx context.Context, timeout time.Duration) ([]transport.DeviceInfo, error) {
	if a.cfg.Mock {
		return nil, errors.New("scanning is only available in Bluetooth mode")
	}
	a.mu.Lock()
	origAddr := a.target
	origPin := a.pin
	client := a.client
	a.mu.Unlock()
	if origAddr == "" || client == nil {
		return nil, errors.New("connect the current radio first")
	}
	// Drop the current BLE session without clearing the saved state file so
	// the original radio can be restored even if the scan is interrupted.
	a.mu.Lock()
	a.target = ""
	a.paused = true
	cancel := a.cancel
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	a.setLink("disconnected", "")
	// Give BlueZ a brief moment to release the connection before scanning.
	for i := 0; i < 20; i++ {
		a.mu.Lock()
		c := a.client
		a.mu.Unlock()
		if c == nil {
			break
		}
		select {
		case <-ctx.Done():
			a.switchSession(origAddr, origPin, true)
			return nil, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	if timeout <= 0 || timeout > 30*time.Second {
		timeout = a.cfg.ScanTimeout
	}
	devices, scanErr := transport.ScanBLE(ctx, a.cfg.AdapterID, timeout)
	a.switchSession(origAddr, origPin, true)
	if scanErr != nil {
		return nil, scanErr
	}
	return devices, nil
}

// SetupAdminOnNode disconnects the current radio, connects to targetAddr,
// adds the current radio's public key to the target node's admin keys (if not
// already present), then reconnects the original radio.
func (a *App) SetupAdminOnNode(ctx context.Context, targetAddr, targetPIN string) (AdminSetupResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if a.cfg.Mock {
		return AdminSetupResult{}, errors.New("admin setup requires Bluetooth mode")
	}
	targetAddr = strings.ToUpper(strings.TrimSpace(targetAddr))
	targetPIN = strings.TrimSpace(targetPIN)
	if targetPIN == "" {
		targetPIN = a.cfg.Pin
	}
	if _, err := net.ParseMAC(targetAddr); err != nil {
		return AdminSetupResult{}, fmt.Errorf("invalid Bluetooth address %q", targetAddr)
	}
	a.mu.Lock()
	origAddr := a.target
	origPin := a.pin
	client := a.client
	a.mu.Unlock()
	if origAddr == "" {
		return AdminSetupResult{}, errors.New("connect the current radio first")
	}
	if targetAddr == origAddr {
		return AdminSetupResult{}, errors.New("target node is the currently connected radio")
	}
	if client == nil || !client.Ready() {
		var err error
		client, err = a.waitForSetupReady(ctx, origAddr, 45*time.Second)
		if err != nil {
			return AdminSetupResult{}, errors.New("original radio is still reconnecting; try again shortly")
		}
	}
	pub := client.SecurityPublicKey()
	if pub == "" {
		return AdminSetupResult{}, errors.New("current radio has not reported its public key yet")
	}
	result := AdminSetupResult{OriginalAddress: origAddr, TargetAddress: targetAddr, PublicKey: pub}

	// Always try to restore the original radio, even if any target step fails.
	switched := false
	defer func() {
		if switched {
			a.switchSession(origAddr, origPin, true)
		}
	}()

	var targetClient *mesh.Client
	var err error
	a.switchSession(targetAddr, targetPIN, false)
	switched = true
	targetClient, err = a.waitForSetupReady(ctx, targetAddr, 60*time.Second)
	if err != nil {
		return result, err
	}

	snap := targetClient.Snapshot()
	for _, n := range snap.Nodes {
		if n.IsSelf {
			result.TargetName = n.LongName
			if result.TargetName == "" {
				result.TargetName = n.ShortName
			}
			break
		}
	}
	info := targetClient.NodeSettings()
	if !info.Available {
		return result, errors.New(info.Reason)
	}
	var sec *mesh.NodeSettingSection
	for i := range info.Sections {
		if info.Sections[i].ID == "security" {
			sec = &info.Sections[i]
			break
		}
	}
	if sec == nil {
		return result, errors.New("target node did not report Security settings")
	}
	values := map[string]any{}
	var keys []string
	for i := 1; i <= 3; i++ {
		key := fmt.Sprintf("admin_key_%d", i)
		val := ""
		for _, f := range sec.Fields {
			if f.Key == key {
				if s, ok := f.Value.(string); ok {
					val = strings.TrimSpace(s)
				}
				break
			}
		}
		keys = append(keys, val)
		if val != "" {
			values[key] = val
			if val == pub {
				result.Already = true
			}
		}
	}
	if result.Already {
		result.Message = "This radio's public key is already an admin key on the target node."
		return result, nil
	}
	slot := -1
	for i, k := range keys {
		if k == "" {
			slot = i
			break
		}
	}
	if slot < 0 {
		return result, errors.New("target node already has 3 admin keys; remove one locally before adding this radio")
	}
	keyField := fmt.Sprintf("admin_key_%d", slot+1)
	values[keyField] = pub
	// Send the whole admin-key set so empty slots are normalised.
	for i := 1; i <= 3; i++ {
		k := fmt.Sprintf("admin_key_%d", i)
		if _, ok := values[k]; !ok {
			values[k] = ""
		}
	}
	if _, err := targetClient.UpdateNodeSettings(ctx, "security", values); err != nil {
		return result, fmt.Errorf("could not update target security settings: %w", err)
	}
	result.Added = true
	result.Message = "Admin key added to the target node. Reconnecting original radio."
	return result, nil
}
