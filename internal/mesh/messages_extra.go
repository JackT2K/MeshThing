package mesh

import (
	"errors"
	"fmt"
	"strings"
)

// threadKeyOf returns the UI thread key ("ch:N" or "dm:PEER") for a message.
func threadKeyOf(m Message) string {
	if m.Direct {
		peer := m.From
		if m.Mine {
			peer = m.To
		}
		return fmt.Sprintf("dm:%d", peer)
	}
	return fmt.Sprintf("ch:%d", m.Channel)
}

// ClearThread removes all messages (including reactions) belonging to one
// channel or direct-message conversation.
func (c *Client) ClearThread(thread string) error {
	thread = strings.TrimSpace(thread)
	if !strings.HasPrefix(thread, "ch:") && !strings.HasPrefix(thread, "dm:") {
		return errors.New("thread must be ch:<index> or dm:<node>")
	}
	c.mu.Lock()
	kept := make([]Message, 0, len(c.msgs))
	for _, m := range c.msgs {
		if threadKeyOf(m) != thread {
			kept = append(kept, m)
		}
	}
	changed := len(kept) != len(c.msgs)
	if changed {
		c.msgs = kept
		c.markHistoryDirtyLocked()
	}
	c.mu.Unlock()
	if changed {
		c.changed()
	}
	return nil
}

// ResendMessage retries a failed or unacknowledged outgoing message and
// replaces the old failed bubble with a fresh send.
func (c *Client) ResendMessage(id uint32) (uint32, error) {
	c.mu.Lock()
	m := c.findMsgLocked(id)
	if m == nil || !m.Mine {
		c.mu.Unlock()
		return 0, errors.New("message not found")
	}
	if m.Status != "failed" && m.Status != "no_ack" {
		c.mu.Unlock()
		return 0, errors.New("only failed or unacknowledged messages can be resent")
	}
	req := SendRequest{Text: m.Text, Channel: m.Channel, ReplyID: m.ReplyID, Reaction: m.Reaction}
	if m.Direct {
		req.Dest = m.To
	}
	c.mu.Unlock()

	newID, err := c.SendText(req)
	if err != nil {
		return newID, err
	}
	c.mu.Lock()
	for i := range c.msgs {
		if c.msgs[i].ID == id {
			c.msgs = append(c.msgs[:i], c.msgs[i+1:]...)
			c.markHistoryDirtyLocked()
			break
		}
	}
	c.mu.Unlock()
	c.changed()
	return newID, nil
}
