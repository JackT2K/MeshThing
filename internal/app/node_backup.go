package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"meshthing/internal/mesh"
)

// NodeBackupMeta describes one locally stored node configuration backup.
type NodeBackupMeta struct {
	ID        string `json:"id"`
	CreatedAt int64  `json:"created_at"`
	NodeNum   uint32 `json:"node_num,omitempty"`
	LongName  string `json:"long_name,omitempty"`
	ShortName string `json:"short_name,omitempty"`
	Sections  int    `json:"sections"`
	Channels  int    `json:"channels"`
	SizeBytes int64  `json:"size_bytes"`
}

func (a *App) backupDir() string {
	for _, f := range []string{a.cfg.SettingsFile, a.cfg.PrefsFile, a.cfg.HistoryFile, a.cfg.StateFile} {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		dir := filepath.Dir(f)
		if dir == "" || dir == "." {
			return ""
		}
		return filepath.Join(dir, "node-backups")
	}
	return ""
}

func validNodeBackupID(id string) bool {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > 80 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return false
		}
	}
	return id != "." && id != ".." && !strings.Contains(id, "..")
}

func nodeBackupPath(dir, id string) string {
	return filepath.Join(dir, strings.TrimSpace(id)+".json")
}

func metaFromBackup(id string, data []byte, b mesh.NodeConfigBackup) NodeBackupMeta {
	created := b.CreatedAt
	if created == 0 {
		created = time.Now().Unix()
	}
	return NodeBackupMeta{
		ID:        id,
		CreatedAt: created,
		NodeNum:   b.NodeNum,
		LongName:  b.LongName,
		ShortName: b.ShortName,
		Sections:  len(b.Sections),
		Channels:  len(b.Channels),
		SizeBytes: int64(len(data)),
	}
}

// ListNodeBackups returns stored backups, newest first.
func (a *App) ListNodeBackups() ([]NodeBackupMeta, error) {
	dir := a.backupDir()
	if dir == "" {
		return nil, errors.New("node backup storage is not configured")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []NodeBackupMeta{}, nil
		}
		return nil, err
	}
	out := make([]NodeBackupMeta, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		if !validNodeBackupID(id) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var b mesh.NodeConfigBackup
		if err := json.Unmarshal(data, &b); err != nil || b.Format != mesh.NodeConfigBackupFormat {
			continue
		}
		out = append(out, metaFromBackup(id, data, b))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt > out[j].CreatedAt
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

// CreateNodeBackup saves the connected node's current editable settings and
// channels as a local JSON backup (mode 0600).
func (a *App) CreateNodeBackup() (NodeBackupMeta, error) {
	dir := a.backupDir()
	if dir == "" {
		return NodeBackupMeta{}, errors.New("node backup storage is not configured")
	}
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return NodeBackupMeta{}, errors.New("not connected to a Meshtastic node")
	}
	backup, err := client.ExportNodeConfig()
	if err != nil {
		return NodeBackupMeta{}, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return NodeBackupMeta{}, fmt.Errorf("create backup directory: %w", err)
	}
	now := time.Now()
	if backup.CreatedAt == 0 {
		backup.CreatedAt = now.Unix()
	}
	data, err := json.MarshalIndent(backup, "", "  ")
	if err != nil {
		return NodeBackupMeta{}, err
	}
	var rnd [2]byte
	_, _ = rand.Read(rnd[:])
	id := fmt.Sprintf("backup-%s-%s", now.Format("20060102-150405"), hex.EncodeToString(rnd[:]))
	path := nodeBackupPath(dir, id)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return NodeBackupMeta{}, fmt.Errorf("write backup: %w", err)
	}
	return metaFromBackup(id, data, backup), nil
}

// ApplyNodeBackup restores a stored backup to the currently connected node.
func (a *App) ApplyNodeBackup(ctx context.Context, id string) error {
	if !validNodeBackupID(id) {
		return errors.New("invalid backup id")
	}
	dir := a.backupDir()
	if dir == "" {
		return errors.New("node backup storage is not configured")
	}
	data, err := os.ReadFile(nodeBackupPath(dir, id))
	if err != nil {
		if os.IsNotExist(err) {
			return errors.New("backup not found")
		}
		return err
	}
	var backup mesh.NodeConfigBackup
	if err := json.Unmarshal(data, &backup); err != nil {
		return fmt.Errorf("backup is not valid JSON: %w", err)
	}
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return mesh.ErrNotReady
	}
	a.log.Info("applying node config backup", "id", id, "node", backup.NodeNum)
	return client.ApplyNodeConfigBackup(ctx, backup)
}

// DeleteNodeBackup removes a stored backup.
func (a *App) DeleteNodeBackup(id string) error {
	if !validNodeBackupID(id) {
		return errors.New("invalid backup id")
	}
	dir := a.backupDir()
	if dir == "" {
		return errors.New("node backup storage is not configured")
	}
	err := os.Remove(nodeBackupPath(dir, id))
	if os.IsNotExist(err) {
		return errors.New("backup not found")
	}
	return err
}
