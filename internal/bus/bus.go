// Package bus is a tiny in-process fan-out for SSE events (state snapshots and
// input actions) from daemons to connected kiosk browsers.
package bus

import (
	"encoding/json"
	"sync"
)

// Bus fans JSON events out to any number of subscribers. Slow subscribers drop
// their oldest queued event instead of blocking publishers.
type Bus struct {
	mu     sync.Mutex
	nextID int
	subs   map[int]chan []byte
}

// New returns an empty bus.
func New() *Bus {
	return &Bus{subs: map[int]chan []byte{}}
}

// Subscribe returns a channel of pre-encoded JSON events and a cancel func.
func (b *Bus) Subscribe() (<-chan []byte, func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextID++
	id := b.nextID
	ch := make(chan []byte, 32)
	b.subs[id] = ch
	cancel := func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if c, ok := b.subs[id]; ok {
			delete(b.subs, id)
			close(c)
		}
	}
	return ch, cancel
}

// Emit encodes {"type": typ, ...fields} and queues it for every subscriber.
func (b *Bus) Emit(typ string, fields map[string]any) {
	event := make(map[string]any, len(fields)+1)
	for k, v := range fields {
		event[k] = v
	}
	event["type"] = typ
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subs {
		select {
		case ch <- data:
		default:
			// Drop the oldest event so the newest state still gets through.
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- data:
			default:
			}
		}
	}
}
