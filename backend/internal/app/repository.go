package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

type User struct {
	ID    string
	Email string
	Name  string
}

type Channel struct {
	ID          string
	Provider    string
	ExternalID  string
	DisplayName string
	Status      string
}

type Contact struct {
	ID          string
	Provider    string
	ExternalID  string
	DisplayName string
	Phone       string
	Email       string
}

type Conversation struct {
	ID         string
	Provider   string
	ExternalID string
	ChannelID  string
	ContactID  string
	Status     string
}

type Message struct {
	ID             string
	Provider       string
	ExternalID     string
	ConversationID string
	Direction      string
	Body           string
}

type WebhookEvent struct {
	ID         string
	Provider   string
	ExternalID string
	EventType  string
	Payload    string
}

func (r *Repository) CreateUser(ctx context.Context, u User) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (id, email, name)
		VALUES (?, ?, ?)
	`, u.ID, u.Email, u.Name)
	return wrapConstraintErr("create user", err)
}

func (r *Repository) CreateChannel(ctx context.Context, c Channel) error {
	if c.Status == "" {
		c.Status = "inactive"
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO channels (id, provider, external_id, display_name, status)
		VALUES (?, ?, ?, ?, ?)
	`, c.ID, c.Provider, c.ExternalID, c.DisplayName, c.Status)
	return wrapConstraintErr("create channel", err)
}

func (r *Repository) CreateContact(ctx context.Context, c Contact) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO contacts (id, provider, external_id, display_name, phone, email)
		VALUES (?, ?, ?, ?, ?, ?)
	`, c.ID, c.Provider, c.ExternalID, c.DisplayName, nullIfEmpty(c.Phone), nullIfEmpty(c.Email))
	return wrapConstraintErr("create contact", err)
}

func (r *Repository) CreateConversation(ctx context.Context, c Conversation) error {
	if c.Status == "" {
		c.Status = "open"
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO conversations (id, provider, external_id, channel_id, contact_id, status)
		VALUES (?, ?, ?, ?, ?, ?)
	`, c.ID, c.Provider, c.ExternalID, c.ChannelID, c.ContactID, c.Status)
	return wrapConstraintErr("create conversation", err)
}

func (r *Repository) CreateMessage(ctx context.Context, m Message) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO messages (id, provider, external_id, conversation_id, direction, body)
		VALUES (?, ?, ?, ?, ?, ?)
	`, m.ID, m.Provider, m.ExternalID, m.ConversationID, m.Direction, m.Body)
	return wrapConstraintErr("create message", err)
}

func (r *Repository) CreateWebhookEventIfNotExists(ctx context.Context, e WebhookEvent) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO webhook_events (id, provider, external_id, event_type, payload)
		VALUES (?, ?, ?, ?, ?)
	`, e.ID, e.Provider, e.ExternalID, e.EventType, e.Payload)
	if err != nil {
		return false, fmt.Errorf("create webhook event: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("create webhook event rows affected: %w", err)
	}
	return affected == 1, nil
}

func nullIfEmpty(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func wrapConstraintErr(op string, err error) error {
	if err == nil {
		return nil
	}
	if isConstraintErr(err) {
		return fmt.Errorf("%s: constraint violation: %w", op, err)
	}
	return fmt.Errorf("%s: %w", op, err)
}

func isConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, sql.ErrNoRows) {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "constraint") || strings.Contains(msg, "unique")
}
