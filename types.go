/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package audit

import (
	"context"
	"time"
)

// ChangeAction represents the type of change
type ChangeAction string

const (
	ActionCreate ChangeAction = "create"
	ActionUpdate ChangeAction = "update"
	ActionDelete ChangeAction = "delete"
)

// ChangeEntry represents a single auditable change with resolved references
type ChangeEntry struct {
	Action      ChangeAction `json:"action"`
	Path        []string     `json:"path"`
	Label       string       `json:"label"`
	OldValue    any          `json:"oldValue"`
	NewValue    any          `json:"newValue"`
	Description string       `json:"description"`

	// Internal fields for reference resolution
	refEntityType   string
	refDisplayField string
}

// AuditDiff contains the complete audit trail for an entity diff
type AuditDiff struct {
	EntityType  string        `json:"entityType"`
	EntityID    any           `json:"entityId"`
	EntityName  string        `json:"entityName,omitempty"`
	Changes     []ChangeEntry `json:"changes"`
	Summary     string        `json:"summary"`
	ChangeCount int           `json:"changeCount"`
	GeneratedAt time.Time     `json:"generatedAt"`
	GeneratedBy string        `json:"generatedBy,omitempty"`
	Metadata    Metadata      `json:"metadata,omitempty"`
}

// Metadata holds additional audit context
type Metadata map[string]any

// RefRequest represents a batch reference resolution request
type RefRequest struct {
	EntityType string
	IDs        []any
}

// ReferenceResolver resolves reference IDs to display values
type ReferenceResolver interface {
	Resolve(ctx context.Context, req RefRequest) (map[any]string, error)
}

// ResolverFunc is a function adapter for ReferenceResolver
type ResolverFunc func(ctx context.Context, req RefRequest) (map[any]string, error)

func (f ResolverFunc) Resolve(ctx context.Context, req RefRequest) (map[any]string, error) {
	return f(ctx, req)
}

// Formatter formats audit diffs for output
type Formatter interface {
	Format(diff AuditDiff) (string, error)
}

// Logger is a minimal logging interface
type Logger interface {
	Debug(msg string, keysAndValues ...any)
	Info(msg string, keysAndValues ...any)
	Warn(msg string, keysAndValues ...any)
	Error(msg string, keysAndValues ...any)
}

// ValueFormatter customizes value display in audit output
type ValueFormatter func(value any) (string, bool)
