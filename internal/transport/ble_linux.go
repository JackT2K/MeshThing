//go:build linux

package transport

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
	"google.golang.org/protobuf/proto"

	pb "meshthing/internal/pb"
)

// Meshtastic BLE phone API (see https://meshtastic.org/docs/development/device/client-api).
const (
	meshServiceUUID = "6ba1b218-15a8-461f-9fa8-5dcae273eafd"
	toRadioUUID     = "f75c76d2-129e-4dad-a1dd-7866124401e7"
	fromRadioUUID   = "2c55e69e-4993-11ed-b878-0242ac120002"
	fromNumUUID     = "ed9da18c-a800-4f66-a670-aa7547e34453"
)

func init() {
	Dial = dialBLE
	ScanBLE = scanBLE
}

func adapterPath(adapterID string) dbus.ObjectPath {
	return dbus.ObjectPath("/org/bluez/" + adapterID)
}

func devicePathFor(adapterID, address string) dbus.ObjectPath {
	mac := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(address), ":", "_"))
	return dbus.ObjectPath("/org/bluez/" + adapterID + "/dev_" + mac)
}

func systemBus() (*dbus.Conn, error) {
	conn, err := dbus.SystemBus()
	if err != nil {
		return nil, fmt.Errorf("connect to system D-Bus (is bluetoothd running?): %w", err)
	}
	return conn, nil
}

func propString(props map[string]dbus.Variant, key string) string {
	if v, ok := props[key]; ok {
		if s, ok := v.Value().(string); ok {
			return s
		}
	}
	return ""
}

func propBool(props map[string]dbus.Variant, key string) bool {
	if v, ok := props[key]; ok {
		if b, ok := v.Value().(bool); ok {
			return b
		}
	}
	return false
}

func propStringSlice(props map[string]dbus.Variant, key string) []string {
	if v, ok := props[key]; ok {
		if s, ok := v.Value().([]string); ok {
			return s
		}
	}
	return nil
}

func propInt16(props map[string]dbus.Variant, key string) int16 {
	v, ok := props[key]
	if !ok {
		return 0
	}
	switch n := v.Value().(type) {
	case int16:
		return n
	case int32:
		return int16(n)
	case int64:
		return int16(n)
	case float64:
		return int16(n)
	}
	return 0
}

func managedObjects(conn *dbus.Conn) (map[dbus.ObjectPath]map[string]map[string]dbus.Variant, error) {
	var objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	err := conn.Object("org.bluez", "/org/bluez").
		Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects)
	if err != nil {
		return nil, err
	}
	return objects, nil
}

func ensurePowered(conn *dbus.Conn, adapterID string) error {
	adapter := conn.Object("org.bluez", adapterPath(adapterID))
	v, err := adapter.GetProperty("org.bluez.Adapter1.Powered")
	if err != nil {
		return fmt.Errorf("bluetooth adapter %s not available: %w", adapterID, err)
	}
	if powered, _ := v.Value().(bool); powered {
		return nil
	}
	if err := adapter.SetProperty("org.bluez.Adapter1.Powered", true); err != nil {
		return fmt.Errorf("power on bluetooth adapter %s: %w", adapterID, err)
	}
	time.Sleep(400 * time.Millisecond)
	return nil
}

func startDiscovery(conn *dbus.Conn, adapterID string) error {
	adapter := conn.Object("org.bluez", adapterPath(adapterID))
	_ = adapter.Call("org.bluez.Adapter1.SetDiscoveryFilter", 0, map[string]any{
		"Transport":     "le",
		"DuplicateData": true,
	}).Err
	err := adapter.Call("org.bluez.Adapter1.StartDiscovery", 0).Err
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "in progress") {
		return nil
	}
	return err
}

func stopDiscovery(conn *dbus.Conn, adapterID string) {
	_ = conn.Object("org.bluez", adapterPath(adapterID)).Call("org.bluez.Adapter1.StopDiscovery", 0).Err
}

func listBlueZDevices(conn *dbus.Conn, adapterID string) ([]DeviceInfo, error) {
	objects, err := managedObjects(conn)
	if err != nil {
		return nil, err
	}
	prefix := "/org/bluez/" + adapterID + "/"
	seen := map[string]DeviceInfo{}
	for path, ifaces := range objects {
		props, ok := ifaces["org.bluez.Device1"]
		if !ok || !strings.HasPrefix(string(path), prefix) {
			continue
		}
		address := propString(props, "Address")
		if address == "" {
			continue
		}
		name := propString(props, "Name")
		if name == "" {
			name = propString(props, "Alias")
		}
		mesh := strings.Contains(strings.ToLower(name), "meshtastic")
		for _, u := range propStringSlice(props, "UUIDs") {
			if strings.EqualFold(strings.TrimSpace(u), meshServiceUUID) {
				mesh = true
				break
			}
		}
		// Skip devices that are already connected to this host unless they
		// expose the Meshtastic service; they are almost never what the user
		// wants to pick from a scan list.
		if propBool(props, "Connected") && !mesh {
			continue
		}
		cur, exists := seen[address]
		info := DeviceInfo{Address: address, Name: name, RSSI: propInt16(props, "RSSI"), Meshtastic: mesh}
		if exists && cur.Name != "" && info.Name == "" {
			info.Name = cur.Name
		}
		if exists && cur.RSSI > info.RSSI && info.RSSI != 0 {
			info.RSSI = cur.RSSI
		}
		seen[address] = info
	}
	out := make([]DeviceInfo, 0, len(seen))
	for _, d := range seen {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Meshtastic != out[j].Meshtastic {
			return out[i].Meshtastic
		}
		if out[i].RSSI != out[j].RSSI {
			return out[i].RSSI > out[j].RSSI
		}
		return out[i].Address < out[j].Address
	})
	return out, nil
}

// scanBLE performs a BlueZ LE discovery and returns devices seen by the adapter.
// Meshtastic nodes are flagged so the UI can sort them first.
func scanBLE(ctx context.Context, adapterID string, timeout time.Duration) ([]DeviceInfo, error) {
	if adapterID == "" {
		adapterID = "hci0"
	}
	if timeout <= 0 || timeout > 30*time.Second {
		timeout = ScanTimeout
	}
	conn, err := systemBus()
	if err != nil {
		return nil, err
	}
	if err := ensurePowered(conn, adapterID); err != nil {
		return nil, err
	}
	if err := startDiscovery(conn, adapterID); err != nil {
		return nil, fmt.Errorf("start BLE scan: %w", err)
	}
	defer stopDiscovery(conn, adapterID)

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
	}
	return listBlueZDevices(conn, adapterID)
}

// findOrDiscoverDevice makes sure BlueZ knows about the peripheral, starting a
// short scan if the device is not already cached. BlueZ refuses to connect to
// devices it has never seen.
func findOrDiscoverDevice(ctx context.Context, conn *dbus.Conn, adapterID, address string) (dbus.ObjectPath, error) {
	want := devicePathFor(adapterID, address)
	if _, err := conn.Object("org.bluez", want).GetProperty("org.bluez.Device1.Address"); err == nil {
		return want, nil
	}
	if err := startDiscovery(conn, adapterID); err != nil {
		return "", fmt.Errorf("start BLE scan: %w", err)
	}
	defer stopDiscovery(conn, adapterID)

	deadline := time.Now().Add(8 * time.Second)
	for {
		if _, err := conn.Object("org.bluez", want).GetProperty("org.bluez.Device1.Address"); err == nil {
			return want, nil
		}
		if time.Now().After(deadline) {
			return "", fmt.Errorf("device %s not found; make sure the node is powered on and in range", address)
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func waitForProperty(ctx context.Context, conn *dbus.Conn, path dbus.ObjectPath, iface, name string, timeout time.Duration) (bool, error) {
	deadline := time.Now().Add(timeout)
	for {
		v, err := conn.Object("org.bluez", path).GetProperty(iface + "." + name)
		if err == nil {
			if b, ok := v.Value().(bool); ok && b {
				return true, nil
			}
		}
		if time.Now().After(deadline) {
			return false, fmt.Errorf("timeout waiting for %s.%s", iface, name)
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func connectAndPair(ctx context.Context, conn *dbus.Conn, devPath dbus.ObjectPath) error {
	dev := conn.Object("org.bluez", devPath)
	if err := dev.Call("org.bluez.Device1.Connect", 0).Err; err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "already connected") {
			return fmt.Errorf("BLE connect: %w", err)
		}
	}
	if _, err := waitForProperty(ctx, conn, devPath, "org.bluez.Device1", "Connected", 10*time.Second); err != nil {
		return fmt.Errorf("BLE connect: %w", err)
	}

	paired := false
	if v, err := dev.GetProperty("org.bluez.Device1.Paired"); err == nil {
		paired, _ = v.Value().(bool)
	}
	if !paired {
		errCh := make(chan error, 1)
		go func() { errCh <- dev.Call("org.bluez.Device1.Pair", 0).Err }()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errCh:
			if err != nil {
				msg := strings.ToLower(err.Error())
				if !strings.Contains(msg, "already") {
					return fmt.Errorf("BLE pairing failed (check the PIN shown on the node): %w", err)
				}
			}
		}
	}
	// Trust the node so BlueZ reconnects without asking for the PIN every time.
	_ = dev.SetProperty("org.bluez.Device1.Trusted", true)
	// Pairing may disconnect/reconnect; make sure we are still connected.
	if v, err := dev.GetProperty("org.bluez.Device1.Connected"); err == nil {
		if connected, _ := v.Value().(bool); !connected {
			if err := dev.Call("org.bluez.Device1.Connect", 0).Err; err != nil && !strings.Contains(strings.ToLower(err.Error()), "already") {
				return fmt.Errorf("BLE reconnect after pairing: %w", err)
			}
		}
	}
	return nil
}

type meshChars struct {
	toRadio   dbus.ObjectPath
	fromRadio dbus.ObjectPath
	fromNum   dbus.ObjectPath
}

func findCharacteristics(conn *dbus.Conn, devPath dbus.ObjectPath) (meshChars, error) {
	objects, err := managedObjects(conn)
	if err != nil {
		return meshChars{}, err
	}
	prefix := string(devPath) + "/"
	services := map[dbus.ObjectPath]string{}
	for path, ifaces := range objects {
		if !strings.HasPrefix(string(path), prefix) {
			continue
		}
		if props, ok := ifaces["org.bluez.GattService1"]; ok {
			services[path] = strings.ToLower(propString(props, "UUID"))
		}
	}
	var out meshChars
	found := map[string]dbus.ObjectPath{}
	for path, ifaces := range objects {
		if !strings.HasPrefix(string(path), prefix) {
			continue
		}
		props, ok := ifaces["org.bluez.GattCharacteristic1"]
		if !ok {
			continue
		}
		svcPath := dbus.ObjectPath("")
		if v, ok := props["Service"]; ok {
			switch p := v.Value().(type) {
			case dbus.ObjectPath:
				svcPath = p
			case string:
				svcPath = dbus.ObjectPath(p)
			}
		}
		if svcPath == "" {
			// Fall back to the path prefix: .../serviceXXXX/charYYYY
			parts := strings.Split(string(path), "/")
			if len(parts) >= 2 {
				svcPath = dbus.ObjectPath(strings.Join(parts[:len(parts)-1], "/"))
			}
		}
		if services[svcPath] != meshServiceUUID {
			continue
		}
		found[strings.ToLower(propString(props, "UUID"))] = path
	}
	var ok bool
	if out.toRadio, ok = found[toRadioUUID]; !ok {
		return meshChars{}, errors.New("Meshtastic GATT characteristic toradio not found")
	}
	if out.fromRadio, ok = found[fromRadioUUID]; !ok {
		return meshChars{}, errors.New("Meshtastic GATT characteristic fromradio not found")
	}
	if out.fromNum, ok = found[fromNumUUID]; !ok {
		return meshChars{}, errors.New("Meshtastic GATT characteristic fromnum not found")
	}
	return out, nil
}

// --- BlueZ pairing agent -------------------------------------------------

type pairingAgent struct {
	conn *dbus.Conn
	path dbus.ObjectPath
	pin  string
}

var agentSeq atomic.Uint64

func registerAgent(conn *dbus.Conn, pin string) (*pairingAgent, error) {
	a := &pairingAgent{
		conn: conn,
		pin:  pin,
		path: dbus.ObjectPath(fmt.Sprintf("/meshthing/agent%d", agentSeq.Add(1))),
	}
	if err := conn.Export(a, a.path, "org.bluez.Agent1"); err != nil {
		return nil, err
	}
	mgr := conn.Object("org.bluez", "/org/bluez")
	register := func() error {
		return mgr.Call("org.bluez.AgentManager1.RegisterAgent", 0, a.path, "KeyboardOnly").Err
	}
	if err := register(); err != nil {
		_ = mgr.Call("org.bluez.AgentManager1.UnregisterAgent", 0, a.path).Err
		if err := register(); err != nil {
			return nil, err
		}
	}
	_ = mgr.Call("org.bluez.AgentManager1.RequestDefaultAgent", 0, a.path).Err
	return a, nil
}

func (a *pairingAgent) unregister() {
	_ = a.conn.Object("org.bluez", "/org/bluez").Call("org.bluez.AgentManager1.UnregisterAgent", 0, a.path).Err
}

func (a *pairingAgent) pinValue() uint32 {
	n, err := strconv.ParseUint(strings.TrimSpace(a.pin), 10, 32)
	if err != nil {
		return 0
	}
	return uint32(n)
}

func (a *pairingAgent) Release() *dbus.Error { return nil }

func (a *pairingAgent) RequestPinCode(device dbus.ObjectPath) (string, *dbus.Error) {
	return a.pin, nil
}

func (a *pairingAgent) DisplayPinCode(device dbus.ObjectPath, pincode string) *dbus.Error {
	return nil
}

func (a *pairingAgent) RequestPasskey(device dbus.ObjectPath) (uint32, *dbus.Error) {
	return a.pinValue(), nil
}

func (a *pairingAgent) DisplayPasskey(device dbus.ObjectPath, passkey uint32, entered uint16) *dbus.Error {
	return nil
}

func (a *pairingAgent) RequestConfirmation(device dbus.ObjectPath, passkey uint32) *dbus.Error {
	return nil
}

func (a *pairingAgent) RequestAuthorization(device dbus.ObjectPath) *dbus.Error {
	return nil
}

func (a *pairingAgent) AuthorizeService(device dbus.ObjectPath, uuid string) *dbus.Error {
	return nil
}

func (a *pairingAgent) Cancel() *dbus.Error { return nil }

// --- BLE transport -------------------------------------------------------

type bleTransport struct {
	conn      *dbus.Conn
	adapterID string
	devPath   dbus.ObjectPath
	chars     meshChars
	agent     *pairingAgent
	recv      chan *pb.FromRadio
	quit      chan struct{}
	drain     chan struct{}

	mu        sync.RWMutex
	closed    bool
	writeMu   sync.Mutex
	closeOnce sync.Once
	log       *slog.Logger
}

func dialBLE(ctx context.Context, opts BLEOptions) (Transport, error) {
	adapterID := strings.TrimSpace(opts.AdapterID)
	if adapterID == "" {
		adapterID = "hci0"
	}
	address := strings.ToUpper(strings.TrimSpace(opts.Address))
	if _, err := net.ParseMAC(address); err != nil {
		return nil, fmt.Errorf("invalid Bluetooth address %q", opts.Address)
	}
	pin := strings.TrimSpace(opts.Pin)
	if pin == "" {
		pin = "123456"
	}
	conn, err := systemBus()
	if err != nil {
		return nil, err
	}
	if err := ensurePowered(conn, adapterID); err != nil {
		return nil, err
	}
	agent, err := registerAgent(conn, pin)
	if err != nil {
		return nil, fmt.Errorf("register BlueZ pairing agent: %w", err)
	}
	success := false
	defer func() {
		if !success {
			agent.unregister()
		}
	}()

	devPath, err := findOrDiscoverDevice(ctx, conn, adapterID, address)
	if err != nil {
		return nil, err
	}
	if err := connectAndPair(ctx, conn, devPath); err != nil {
		return nil, err
	}
	if _, err := waitForProperty(ctx, conn, devPath, "org.bluez.Device1", "ServicesResolved", 12*time.Second); err != nil {
		return nil, fmt.Errorf("discover GATT services: %w", err)
	}
	chars, err := findCharacteristics(conn, devPath)
	if err != nil {
		return nil, err
	}

	t := &bleTransport{
		conn:      conn,
		adapterID: adapterID,
		devPath:   devPath,
		chars:     chars,
		agent:     agent,
		recv:      make(chan *pb.FromRadio, 512),
		quit:      make(chan struct{}),
		drain:     make(chan struct{}, 1),
		log:       slog.Default().With("component", "ble", "addr", address),
	}
	if err := t.startNotify(); err != nil {
		t.Close()
		return nil, fmt.Errorf("enable BLE notifications: %w", err)
	}
	go t.run()
	success = true
	return t, nil
}

func (t *bleTransport) Recv() <-chan *pb.FromRadio { return t.recv }

func (t *bleTransport) isClosed() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.closed
}

func (t *bleTransport) emit(fr *pb.FromRadio) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.closed {
		return
	}
	select {
	case t.recv <- fr:
	default:
		t.log.Warn("BLE receive buffer full; dropping packet", "id", fr.GetId())
	}
}

func (t *bleTransport) startNotify() error {
	err := t.conn.Object("org.bluez", t.chars.fromNum).Call("org.bluez.GattCharacteristic1.StartNotify", 0).Err
	if err != nil {
		return err
	}
	// A best-effort read of the initial wake counter, as documented by the
	// Meshtastic client API.
	var counter []byte
	_ = t.conn.Object("org.bluez", t.chars.fromNum).Call("org.bluez.GattCharacteristic1.ReadValue", 0, map[string]any{}).Store(&counter)
	return nil
}

func (t *bleTransport) readFromRadio() ([]byte, error) {
	var out []byte
	err := t.conn.Object("org.bluez", t.chars.fromRadio).
		Call("org.bluez.GattCharacteristic1.ReadValue", 0, map[string]any{}).Store(&out)
	return out, err
}

// drainFromRadio reads FromRadio packets until the node reports an empty
// mailbox. The Meshtastic BLE API is pull-based: FromNum only tells us that
// something is waiting.
func (t *bleTransport) drainFromRadio() {
	for i := 0; i < 1024; i++ {
		if t.isClosed() {
			return
		}
		data, err := t.readFromRadio()
		if err != nil {
			// Transient errors happen while pairing/bonding or right after a
			// reconnect; the ticker will retry.
			return
		}
		if len(data) == 0 {
			return
		}
		fr := &pb.FromRadio{}
		if err := proto.Unmarshal(data, fr); err != nil {
			t.log.Warn("ignoring malformed FromRadio packet", "err", err, "bytes", len(data))
			continue
		}
		t.emit(fr)
	}
}

func (t *bleTransport) run() {
	sigCh := make(chan *dbus.Signal, 128)
	t.conn.Signal(sigCh)
	defer t.conn.RemoveSignal(sigCh)
	match := dbus.WithMatchInterface("org.freedesktop.DBus.Properties")
	_ = t.conn.AddMatchSignal(match)
	defer func() { _ = t.conn.RemoveMatchSignal(match) }()

	t.drainFromRadio()
	ticker := time.NewTicker(600 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-t.quit:
			return
		case sig, ok := <-sigCh:
			if !ok {
				return
			}
			if sig.Name == "org.freedesktop.DBus.PropertiesChanged" && sig.Path == t.chars.fromNum {
				t.drainFromRadio()
			}
		case <-t.drain:
			t.drainFromRadio()
		case <-ticker.C:
			v, err := t.conn.Object("org.bluez", t.devPath).GetProperty("org.bluez.Device1.Connected")
			if err == nil {
				if connected, _ := v.Value().(bool); !connected {
					t.log.Info("BLE link lost")
					t.Close()
					return
				}
			}
			t.drainFromRadio()
		}
	}
}

func (t *bleTransport) Send(msg *pb.ToRadio) error {
	if msg == nil {
		return nil
	}
	if t.isClosed() {
		return errors.New("BLE link is closed")
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return fmt.Errorf("encode ToRadio: %w", err)
	}
	t.writeMu.Lock()
	err = t.conn.Object("org.bluez", t.chars.toRadio).
		Call("org.bluez.GattCharacteristic1.WriteValue", 0, data, map[string]any{"type": "request"}).Err
	t.writeMu.Unlock()
	if err != nil {
		return fmt.Errorf("BLE write: %w", err)
	}
	select {
	case t.drain <- struct{}{}:
	default:
	}
	return nil
}

func (t *bleTransport) Close() error {
	t.closeOnce.Do(func() {
		t.mu.Lock()
		t.closed = true
		close(t.quit)
		close(t.recv)
		t.mu.Unlock()

		go func() {
			_ = t.conn.Object("org.bluez", t.chars.fromNum).Call("org.bluez.GattCharacteristic1.StopNotify", 0).Err
			_ = t.conn.Object("org.bluez", t.devPath).Call("org.bluez.Device1.Disconnect", 0).Err
			if t.agent != nil {
				t.agent.unregister()
			}
		}()
	})
	return nil
}
