/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package audit_test

import (
	"context"
	"strings"
	"testing"
	"time"

	audit "github.com/rkoshy/audit-trail"
)

type Queue struct {
	ID          int       `audit:"id,entityId"`
	Name        string    `audit:"name,entityName"`
	Description string    `audit:"description"`
	OwnerID     int       `audit:"ownerId,ref:user,display:email"`
	Tags        []Tag     `audit:"tags"`
	Enabled     bool      `audit:"enabled"`
	CreatedAt   time.Time `audit:"createdAt,immutable"`
}

type Tag struct {
	ID    int    `audit:"id,identity"`
	Key   string `audit:"key"`
	Value string `audit:"value"`
}

func TestDiff_SimpleFields(t *testing.T) {
	before := Queue{
		ID:          123,
		Name:        "Sales",
		Description: "Sales queue",
		Enabled:     true,
	}

	after := Queue{
		ID:          123,
		Name:        "Support",
		Description: "Support queue",
		Enabled:     false,
	}

	auditor := audit.New()
	diff, err := auditor.DiffEntity(context.Background(), "queue", 123, "Sales", before, after)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}

	if len(diff.Changes) != 3 {
		t.Errorf("Expected 3 changes, got %d", len(diff.Changes))
		for i, c := range diff.Changes {
			t.Logf("Change %d: %s path=%v", i, c.Action, c.Path)
		}
	}

	// Check name change
	nameChange := findChange(diff.Changes, "name")
	if nameChange == nil {
		t.Fatal("Name change not found")
	}
	if nameChange.OldValue != "Sales" {
		t.Errorf("Expected old name 'Sales', got %v", nameChange.OldValue)
	}
	if nameChange.NewValue != "Support" {
		t.Errorf("Expected new name 'Support', got %v", nameChange.NewValue)
	}
	if nameChange.Label != "Name" {
		t.Errorf("Expected label 'Name', got %s", nameChange.Label)
	}
}

func TestDiff_WithResolver(t *testing.T) {
	userResolver := audit.NewMapResolver(map[any]string{
		100: "alice@example.com",
		200: "bob@example.com",
	})

	before := Queue{
		ID:      123,
		Name:    "Sales",
		OwnerID: 100,
	}

	after := Queue{
		ID:      123,
		Name:    "Sales",
		OwnerID: 200,
	}

	auditor := audit.New(
		audit.WithResolver("user", userResolver),
	)

	diff, err := auditor.DiffEntity(context.Background(), "queue", 123, "Sales", before, after)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}

	ownerChange := findChange(diff.Changes, "ownerId")
	if ownerChange == nil {
		t.Fatal("Owner change not found")
	}

	if !strings.Contains(ownerChange.Description, "alice@example.com") {
		t.Errorf("Expected description to contain 'alice@example.com', got: %s", ownerChange.Description)
	}
	if !strings.Contains(ownerChange.Description, "bob@example.com") {
		t.Errorf("Expected description to contain 'bob@example.com', got: %s", ownerChange.Description)
	}
}

func TestDiff_IdentitySlice(t *testing.T) {
	before := Queue{
		ID:   123,
		Name: "Sales",
		Tags: []Tag{
			{ID: 1, Key: "region", Value: "us-west"},
			{ID: 2, Key: "priority", Value: "high"},
		},
	}

	after := Queue{
		ID:   123,
		Name: "Sales",
		Tags: []Tag{
			{ID: 1, Key: "region", Value: "us-east"},
			{ID: 3, Key: "tier", Value: "premium"},
		},
	}

	auditor := audit.New()
	diff, err := auditor.Diff(context.Background(), before, after)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}

	if len(diff.Changes) < 2 {
		t.Errorf("Expected at least 2 changes, got %d", len(diff.Changes))
		for i, c := range diff.Changes {
			t.Logf("Change %d: %s path=%v desc=%s", i, c.Action, c.Path, c.Description)
		}
	}
}

func TestDiff_NoChanges(t *testing.T) {
	queue := Queue{
		ID:          123,
		Name:        "Sales",
		Description: "Sales queue",
	}

	auditor := audit.New()
	diff, err := auditor.Diff(context.Background(), queue, queue)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}

	if len(diff.Changes) != 0 {
		t.Errorf("Expected 0 changes, got %d", len(diff.Changes))
	}

	if diff.Summary != "No changes" {
		t.Errorf("Expected summary 'No changes', got %s", diff.Summary)
	}
}

func TestDiff_ImmutableField(t *testing.T) {
	before := Queue{
		ID:        123,
		Name:      "Sales",
		CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	after := Queue{
		ID:        123,
		Name:      "Sales",
		CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	auditor := audit.New()
	diff, err := auditor.Diff(context.Background(), before, after)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}

	if len(diff.Changes) != 0 {
		t.Errorf("Expected 0 changes (immutable field), got %d", len(diff.Changes))
		for i, c := range diff.Changes {
			t.Logf("Change %d: %s path=%v", i, c.Action, c.Path)
		}
	}
}

func TestDiff_EntityMetadata(t *testing.T) {
	before := Queue{ID: 123, Name: "Sales"}
	after := Queue{ID: 123, Name: "Support"}

	auditor := audit.New(
		audit.WithGeneratedBy("admin"),
		audit.WithMetadata("reason", "restructuring"),
	)

	diff, err := auditor.DiffEntity(context.Background(), "queue", 123, "Sales", before, after)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}

	if diff.EntityType != "queue" {
		t.Errorf("Expected entityType 'queue', got %s", diff.EntityType)
	}
	if diff.EntityID != 123 {
		t.Errorf("Expected entityID 123, got %v", diff.EntityID)
	}
	if diff.EntityName != "Sales" {
		t.Errorf("Expected entityName 'Sales', got %s", diff.EntityName)
	}
	if diff.GeneratedBy != "admin" {
		t.Errorf("Expected generatedBy 'admin', got %s", diff.GeneratedBy)
	}
	if diff.Metadata["reason"] != "restructuring" {
		t.Errorf("Expected metadata reason 'restructuring', got %v", diff.Metadata["reason"])
	}
}

func TestDiff_Summary(t *testing.T) {
	before := Queue{ID: 123, Name: "Sales", Description: "old", Enabled: true}
	after := Queue{ID: 123, Name: "Support", Description: "new", Enabled: false}

	auditor := audit.New()
	diff, err := auditor.Diff(context.Background(), before, after)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}

	if !strings.Contains(diff.Summary, "updated") {
		t.Errorf("Expected summary to contain 'updated', got: %s", diff.Summary)
	}
}

func TestDiff_DiffTagFallback(t *testing.T) {
	// Struct with only diff tags (no audit tags) should still work
	type LegacyStruct struct {
		ID   int    `diff:"id,identifier"`
		Name string `diff:"name"`
	}

	before := LegacyStruct{ID: 1, Name: "old"}
	after := LegacyStruct{ID: 1, Name: "new"}

	auditor := audit.New()
	diff, err := auditor.Diff(context.Background(), before, after)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}

	if len(diff.Changes) != 1 {
		t.Errorf("Expected 1 change, got %d", len(diff.Changes))
	}
}

func TestFormatter_Text(t *testing.T) {
	diff := audit.AuditDiff{
		EntityType:  "queue",
		EntityID:    123,
		EntityName:  "Sales",
		Summary:     "1 updated",
		ChangeCount: 1,
		GeneratedAt: time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
		GeneratedBy: "admin",
		Changes: []audit.ChangeEntry{
			{
				Action:      audit.ActionUpdate,
				Path:        []string{"name"},
				Label:       "Name",
				OldValue:    "Sales",
				NewValue:    "Support",
				Description: "Name changed from Sales to Support",
			},
		},
	}

	formatter := &audit.TextFormatter{}
	output, err := formatter.Format(diff)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	if !strings.Contains(output, "Entity: queue") {
		t.Error("Expected output to contain entity type")
	}
	if !strings.Contains(output, "Name changed from Sales to Support") {
		t.Error("Expected output to contain change description")
	}
}

func TestFormatter_JSON(t *testing.T) {
	diff := audit.AuditDiff{
		EntityType:  "queue",
		EntityID:    123,
		Summary:     "1 updated",
		ChangeCount: 1,
		GeneratedAt: time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
		Changes: []audit.ChangeEntry{
			{
				Action:   audit.ActionUpdate,
				Label:    "Name",
				OldValue: "Sales",
				NewValue: "Support",
			},
		},
	}

	formatter := &audit.JSONFormatter{Indent: true}
	output, err := formatter.Format(diff)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	if !strings.Contains(output, `"entityType": "queue"`) {
		t.Error("Expected JSON to contain entityType")
	}
	if !strings.Contains(output, `"action": "update"`) {
		t.Error("Expected JSON to contain action")
	}
}

func TestFormatter_Markdown(t *testing.T) {
	diff := audit.AuditDiff{
		EntityType:  "queue",
		EntityID:    123,
		Summary:     "1 updated",
		ChangeCount: 1,
		GeneratedAt: time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
		Changes: []audit.ChangeEntry{
			{
				Action:      audit.ActionUpdate,
				Description: "Name changed from Sales to Support",
			},
		},
	}

	formatter := &audit.MarkdownFormatter{}
	output, err := formatter.Format(diff)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	if !strings.Contains(output, "# Audit Trail") {
		t.Error("Expected Markdown to contain header")
	}
	if !strings.Contains(output, "Name changed from Sales to Support") {
		t.Error("Expected Markdown to contain change description")
	}
}

// Helpers

func findChange(changes []audit.ChangeEntry, pathLast string) *audit.ChangeEntry {
	for i, change := range changes {
		if len(change.Path) > 0 && change.Path[len(change.Path)-1] == pathLast {
			return &changes[i]
		}
	}
	return nil
}
