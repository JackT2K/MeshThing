// Package mesh implements the Meshtastic phone API client: connection
// handshake, node/channel state, text messaging and delivery tracking.
package mesh

// BroadcastAddr is the Meshtastic broadcast destination node number.
const BroadcastAddr uint32 = 0xFFFFFFFF

// MaxMessageBytes mirrors meshtastic.Constants.DATA_PAYLOAD_LEN. Meshtastic
// text messages are limited to 233 bytes of UTF-8.
const MaxMessageBytes = 233

// Channel is a configured (enabled) Meshtastic channel.
type Channel struct {
	Index   int32  `json:"index"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	Primary bool   `json:"primary"`
}

// TracerouteResult is the latest traceroute reply received from a node.
// SNR values are stored raw as transmitted by Meshtastic (dB * 4; -128 means
// unknown).
type TracerouteResult struct {
	Time       int64    `json:"time"`
	Route      []uint32 `json:"route,omitempty"`
	RouteBack  []uint32 `json:"route_back,omitempty"`
	SnrTowards []int32  `json:"snr_towards,omitempty"`
	SnrBack    []int32  `json:"snr_back,omitempty"`
}

// Neighbor is one link from a NeighborInfo report (SNR in dB).
type Neighbor struct {
	NodeID uint32  `json:"node_id"`
	Snr    float32 `json:"snr"`
}

// Waypoint is a shared location from the WAYPOINT_APP port.
type Waypoint struct {
	ID          uint32  `json:"id"`
	From        uint32  `json:"from,omitempty"`
	Channel     uint32  `json:"channel,omitempty"`
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	Icon        uint32  `json:"icon,omitempty"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Expire      int64   `json:"expire,omitempty"`
	LockedTo    uint32  `json:"locked_to,omitempty"`
	Time        int64   `json:"time,omitempty"`
	Mine        bool    `json:"mine,omitempty"`
}

// SendWaypointRequest is the payload accepted by POST /api/waypoint.
type SendWaypointRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Icon        uint32  `json:"icon,omitempty"`
	Expire      int64   `json:"expire,omitempty"`
	Channel     uint32  `json:"channel,omitempty"`
}

// DeleteWaypointRequest is the payload accepted by POST /api/waypoint/delete.
type DeleteWaypointRequest struct {
	ID      uint32 `json:"id"`
	Channel uint32 `json:"channel,omitempty"`
}

// Node is a known mesh participant.
type Node struct {
	Num                uint32            `json:"num"`
	UserID             string            `json:"user_id,omitempty"`
	LongName           string            `json:"long_name"`
	ShortName          string            `json:"short_name"`
	HwModel            string            `json:"hw_model,omitempty"`
	Role               string            `json:"role,omitempty"`
	Battery            *int              `json:"battery,omitempty"`
	Voltage            float32           `json:"voltage,omitempty"`
	ChannelUtilization *float32          `json:"channel_utilization,omitempty"`
	AirUtilTx          *float32          `json:"air_util_tx,omitempty"`
	UptimeSeconds      *uint32           `json:"uptime_seconds,omitempty"`
	Snr                float32           `json:"snr"`
	LastHeard          uint32            `json:"last_heard"`
	HopsAway           int32             `json:"hops_away"`
	Latitude           *float64          `json:"latitude,omitempty"`
	Longitude          *float64          `json:"longitude,omitempty"`
	Altitude           *int32            `json:"altitude,omitempty"`
	EnvTemperature     *float32          `json:"env_temperature,omitempty"`
	EnvHumidity        *float32          `json:"env_humidity,omitempty"`
	EnvPressure        *float32          `json:"env_pressure,omitempty"`
	EnvGasResistance   *float32          `json:"env_gas_resistance,omitempty"`
	EnvVoltage         *float32          `json:"env_voltage,omitempty"`
	EnvCurrent         *float32          `json:"env_current,omitempty"`
	EnvLux             *float32          `json:"env_lux,omitempty"`
	EnvIaq             *uint32           `json:"env_iaq,omitempty"`
	AirPm25            *uint32           `json:"air_pm25,omitempty"`
	AirPm10            *uint32           `json:"air_pm10,omitempty"`
	AirPm100           *uint32           `json:"air_pm100,omitempty"`
	TelemetryTime      int64             `json:"telemetry_time,omitempty"`
	Traceroute         *TracerouteResult `json:"traceroute,omitempty"`
	Neighbors          []Neighbor        `json:"neighbors,omitempty"`
	NeighborTime       int64             `json:"neighbor_time,omitempty"`
	ViaMqtt            bool              `json:"via_mqtt,omitempty"`
	IsFavorite         bool              `json:"is_favorite,omitempty"`
	IsSelf             bool              `json:"is_self,omitempty"`
}

// Message is a text message stored for the chat UI. Incoming messages have an
// empty Status; outgoing messages track sending/sent/delivered/failed/no_ack.
type Message struct {
	ID           uint32  `json:"id"`
	From         uint32  `json:"from"`
	To           uint32  `json:"to"`
	Channel      uint32  `json:"channel"`
	Text         string  `json:"text"`
	ReplyID      uint32  `json:"reply_id,omitempty"`
	Reaction     bool    `json:"reaction,omitempty"`
	Time         int64   `json:"time"`
	RxSnr        float32 `json:"rx_snr,omitempty"`
	Hops         *int32  `json:"hops,omitempty"`
	Direct       bool    `json:"direct"`
	Mine         bool    `json:"mine"`
	Status       string  `json:"status,omitempty"`
	StatusDetail string  `json:"status_detail,omitempty"`
}

// State is the complete snapshot consumed by the web UI.
type State struct {
	Mode            string     `json:"mode"`
	Link            string     `json:"link"`
	LinkError       string     `json:"link_error,omitempty"`
	TargetAddr      string     `json:"target_addr,omitempty"`
	BTName          string     `json:"bt_name,omitempty"`
	MyNodeNum       uint32     `json:"my_node_num"`
	Firmware        string     `json:"firmware,omitempty"`
	Region          string     `json:"region,omitempty"`
	ModemPreset     string     `json:"modem_preset,omitempty"`
	HopLimit        uint32     `json:"hop_limit"`
	Role            string     `json:"role,omitempty"`
	Channels        []Channel  `json:"channels"`
	Nodes           []Node     `json:"nodes"`
	Messages        []Message  `json:"messages"`
	Waypoints       []Waypoint `json:"waypoints,omitempty"`
	MaxMessageBytes int        `json:"max_message_bytes"`
}

// SendRequest is the payload accepted by POST /api/send.
type SendRequest struct {
	Text     string `json:"text"`
	Channel  uint32 `json:"channel"`
	Dest     uint32 `json:"dest"` // 0 means broadcast on Channel
	ReplyID  uint32 `json:"reply_id,omitempty"`
	Reaction bool   `json:"reaction,omitempty"`
	WantAck  bool   `json:"want_ack,omitempty"`
}
