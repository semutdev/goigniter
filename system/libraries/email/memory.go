package email

import "sync"

// MemoryMailer is a thread-safe in-memory Mailer designed for unit and integration tests.
// It runs full MIME & address validation on every Send call without making network connections.
type MemoryMailer struct {
	mu          sync.RWMutex
	defaultFrom string
	sent        []Message
	rawPayloads [][]byte
}

// NewMemory creates a new MemoryMailer with an optional default From address.
func NewMemory(defaultFrom ...string) *MemoryMailer {
	var def string
	if len(defaultFrom) > 0 {
		def = defaultFrom[0]
	}
	return &MemoryMailer{defaultFrom: def}
}

// Send validates msg and records a copy in memory.
func (m *MemoryMailer) Send(msg Message) error {
	_, _, raw, err := BuildMIME(msg, m.defaultFrom)
	if err != nil {
		return err
	}
	if msg.From == "" {
		msg.From = m.defaultFrom
	}

	// Copy slices so later caller mutations do not alter recorded history
	cp := msg
	cp.To = append([]string(nil), msg.To...)
	cp.CC = append([]string(nil), msg.CC...)
	cp.BCC = append([]string(nil), msg.BCC...)
	cp.Attachments = append([]Attachment(nil), msg.Attachments...)

	m.mu.Lock()
	m.sent = append(m.sent, cp)
	m.rawPayloads = append(m.rawPayloads, raw)
	m.mu.Unlock()
	return nil
}

// Sent returns a copy of all sent messages in chronological order.
func (m *MemoryMailer) Sent() []Message {
	m.mu.RLock()
	out := make([]Message, len(m.sent))
	copy(out, m.sent)
	m.mu.RUnlock()
	return out
}

// Count returns the number of sent messages.
func (m *MemoryMailer) Count() int {
	m.mu.RLock()
	n := len(m.sent)
	m.mu.RUnlock()
	return n
}

// Last returns the most recently sent message and whether at least one message exists.
func (m *MemoryMailer) Last() (Message, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.sent) == 0 {
		return Message{}, false
	}
	return m.sent[len(m.sent)-1], true
}

// LastRaw returns the compiled RFC 5322 / MIME bytes of the most recently sent message.
func (m *MemoryMailer) LastRaw() []byte {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.rawPayloads) == 0 {
		return nil
	}
	cp := make([]byte, len(m.rawPayloads[len(m.rawPayloads)-1]))
	copy(cp, m.rawPayloads[len(m.rawPayloads)-1])
	return cp
}

// Reset clears all recorded messages.
func (m *MemoryMailer) Reset() {
	m.mu.Lock()
	m.sent = nil
	m.rawPayloads = nil
	m.mu.Unlock()
}
