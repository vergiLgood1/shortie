// Package mailer sends the few transactional emails Shortie needs. It is an
// interface so tests and local development never touch the network.
package mailer

import "context"

// Mailer sends one HTML email.
type Mailer interface {
	Send(ctx context.Context, to, subject, html string) error
}

// Message is a sent email, kept by Fake so tests can read the token link.
type Message struct {
	To      string
	Subject string
	HTML    string
}
