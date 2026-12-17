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

// Node is a known mesh participant.
type Node struct {
	Num        uint32   `json:"num"`
	UserID     string   `json:"user_id,omitempty"`
	LongName   string   `json:"long_name"`
	ShortName  string   `json:"short_name"`
	HwModel    string   `json:"hw_model,omitempty"`
	Role       string   `json:"role,omitempty"`
	Battery    *int     `json:"battery,omitempty"`
	Voltage    float32  `json:"voltage,omitempty"`
	Snr        float32  `json:"snr"`
	LastHeard  uint32   `json:"last_heard"`
	HopsAway   int32    `json:"hops_away"`
	Latitude   *float64 `json:"latitude,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`
	Altitude   *int32   `json:"altitude,omitempty"`
	ViaMqtt    bool     `json:"via_mqtt,omitempty"`
	IsFavorite bool     `json:"is_favorite,omitempty"`
	IsSelf     bool     `json:"is_self,omitempty"`
}

// Message is a text message stored for the chat UI. Incoming messages have an
// empty Status; outgoing messages track sending/sent/delivered/failed/no_ack.
type Message struct {
	ID           uint32  `json:"id"`
	From         uint32  `json:"from"`
	To           uint32  `json:"to"`
	Channel      uint32  `json:"channel"`
	Text         string  `json:"text"`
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
	Mode            string    `json:"mode"`
	Link            string    `json:"link"`
	LinkError       string    `json:"link_error,omitempty"`
	TargetAddr      string    `json:"target_addr,omitempty"`
	BTName          string    `json:"bt_name,omitempty"`
	MyNodeNum       uint32    `json:"my_node_num"`
	Firmware        string    `json:"firmware,omitempty"`
	Region          string    `json:"region,omitempty"`
	ModemPreset     string    `json:"modem_preset,omitempty"`
	HopLimit        uint32    `json:"hop_limit"`
	Role            string    `json:"role,omitempty"`
	Channels        []Channel `json:"channels"`
	Nodes           []Node    `json:"nodes"`
	Messages        []Message `json:"messages"`
	MaxMessageBytes int       `json:"max_message_bytes"`
}

// SendRequest is the payload accepted by POST /api/send.
type SendRequest struct {
	Text    string `json:"text"`
	Channel uint32 `json:"channel"`
	Dest    uint32 `json:"dest"` // 0 means broadcast on Channel
	WantAck bool   `json:"want_ack,omitempty"`
}
