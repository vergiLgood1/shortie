package mailer

import (
	"context"
	"sync"
)

// Fake keeps the last message in memory. Tests read Last to recover the token
// that a real inbox would receive.
type Fake struct {
	mu    sync.Mutex
	Last  Message
	Count int
}

func (f *Fake) Send(ctx context.Context, to, subject, html string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Last = Message{To: to, Subject: subject, HTML: html}
	f.Count++
	return nil
}

// Messages returns how many emails were sent.
func (f *Fake) Messages() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Count
}

// LastMessage returns the most recent email.
func (f *Fake) LastMessage() Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Last
}
