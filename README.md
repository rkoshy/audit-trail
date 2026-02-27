# audit-trail

[![Go Reference](https://pkg.go.dev/badge/github.com/rkoshy/audit-trail.svg)](https://pkg.go.dev/github.com/rkoshy/audit-trail)
[![CI](https://github.com/rkoshy/audit-trail/actions/workflows/ci.yml/badge.svg)](https://github.com/rkoshy/audit-trail/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/rkoshy/audit-trail/branch/main/graph/badge.svg)](https://codecov.io/gh/rkoshy/audit-trail)
[![Go Report Card](https://goreportcard.com/badge/github.com/rkoshy/audit-trail)](https://goreportcard.com/report/github.com/rkoshy/audit-trail)

A Go library for generating human-readable audit trails from struct diffs with reference resolution and identity-based slice comparison.

Forked from [r3labs/diff](https://github.com/r3labs/diff) and extended for audit use cases.

## Features

- **Struct tags for audit metadata** (`audit:"name,label:Display Name,identity,ref:user"`)
- **Reference resolution** (resolve IDs to display names via pluggable resolvers)
- **Human-readable descriptions** ("Queue Name changed from 'Sales' to 'Support'")
- **Identity-based slice comparison** (match by ID instead of position)
- **Multiple formatters** (Text, JSON, Markdown)
- **Backward compatible** with `diff:"..."` tags from r3labs/diff

## Installation

```bash
go get github.com/rkoshy/audit-trail@latest
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    audit "github.com/rkoshy/audit-trail"
)

type Queue struct {
    ID      int    `audit:"id,entityId"`
    Name    string `audit:"name,entityName"`
    OwnerID int    `audit:"ownerId,ref:user,display:email"`
}

func main() {
    before := Queue{ID: 123, Name: "Sales", OwnerID: 100}
    after := Queue{ID: 123, Name: "Support", OwnerID: 200}

    // Create resolver
    userResolver := audit.NewMapResolver(map[any]string{
        100: "alice@example.com",
        200: "bob@example.com",
    })

    // Generate diff
    auditor := audit.New(audit.WithResolver("user", userResolver))
    diff, _ := auditor.DiffEntity(context.Background(), "queue", 123, "Sales", before, after)

    // Format output
    output, _ := auditor.Format(*diff)
    fmt.Println(output)
}
```

## Tag Syntax

```go
type MyStruct struct {
    ID       int       `audit:"id,entityId"`               // Entity ID field
    Name     string    `audit:"name,entityName"`            // Entity name field
    OwnerID  int       `audit:"ownerId,ref:user,display:email"` // Reference field
    Status   string    `audit:"status,label:Queue Status"`  // Custom label
    Tags     []Tag     `audit:"tags"`                       // Slice of structs
    Internal string    `audit:"-"`                          // Skip field
    Created  time.Time `audit:"created,immutable"`          // Immutable field
}

type Tag struct {
    ID    int    `audit:"id,identity"`  // Identity field for slice matching
    Key   string `audit:"key"`
    Value string `audit:"value"`
}
```

### Tag Options

| Option | Description |
|--------|-------------|
| `-` | Skip this field entirely |
| `identity` | Use this field as the slice element identity key |
| `immutable` | Skip this field in diffs (changes ignored) |
| `entityId` | This field provides the entity ID for AuditDiff |
| `entityName` | This field provides the entity name for AuditDiff |
| `label:X` | Human-readable field label (default: auto from CamelCase) |
| `ref:X` | This field is a reference to entity type X |
| `display:X` | When resolving a ref, show field X from the referenced entity |

## Resolvers

Register resolvers to translate foreign key IDs to display values:

```go
auditor := audit.New(
    audit.WithResolverFunc("user", func(ctx context.Context, req audit.RefRequest) (map[any]string, error) {
        // Query users by IDs, return map[id]displayValue
        return db.GetUserEmails(ctx, req.IDs)
    }),
)
```

Built-in resolvers:
- `MapResolver` — in-memory map (useful for testing)
- `ChainResolver` — tries multiple resolvers in order

## Formatters

```go
// Text (default)
auditor := audit.New()

// JSON
auditor := audit.New(audit.WithFormatter(&audit.JSONFormatter{Indent: true}))

// Markdown
auditor := audit.New(audit.WithFormatter(&audit.MarkdownFormatter{}))
```

## Sample Output

### Example 1: Queue update with reference resolution

Given a queue struct with an owner reference field:

```go
type Queue struct {
    ID          int    `audit:"id,entityId"`
    Name        string `audit:"name,entityName"`
    Description string `audit:"description"`
    OwnerID     int    `audit:"ownerId,label:Owner,ref:user,display:email"`
    Enabled     bool   `audit:"enabled"`
    MaxWaitSec  int    `audit:"maxWaitSec,label:Max Wait Time (sec)"`
}
```

Changing the description, owner, and max wait time produces:

```json
{
  "entityType": "Queue",
  "entityId": 42,
  "entityName": "Sales",
  "changes": [
    {
      "action": "update",
      "path": ["description"],
      "label": "Description",
      "oldValue": "Sales inquiries",
      "newValue": "Sales and billing inquiries",
      "description": "Description changed from Sales inquiries to Sales and billing inquiries"
    },
    {
      "action": "update",
      "path": ["ownerId"],
      "label": "Owner",
      "oldValue": 100,
      "newValue": 200,
      "description": "Owner changed from alice@example.com to bob@example.com"
    },
    {
      "action": "update",
      "path": ["maxWaitSec"],
      "label": "Max Wait Time (sec)",
      "oldValue": 60,
      "newValue": 120,
      "description": "Max Wait Time (sec) changed from 60 to 120"
    }
  ],
  "summary": "3 updated",
  "changeCount": 3,
  "generatedAt": "2025-06-15T14:30:00Z",
  "generatedBy": "admin@example.com"
}
```

The same diff rendered as **text**:

```
Entity: Queue (ID: 42) - Sales
Generated: 2025-06-15T14:30:00Z
By: admin@example.com
Summary: 3 updated

Changes:
1. Description changed from Sales inquiries to Sales and billing inquiries
2. Owner changed from alice@example.com to bob@example.com
3. Max Wait Time (sec) changed from 60 to 120
```

Note how `ownerId` values `100` and `200` are resolved to `alice@example.com` and `bob@example.com` via the registered user resolver.

### Example 2: Agent update with identity-based slice diffing

Given an agent struct with a slice of actions matched by name:

```go
type Agent struct {
    ID          string   `audit:"id,entityId"`
    Name        string   `audit:"name,entityName"`
    AIModel     string   `audit:"aiModel,label:AI Model"`
    Active      bool     `audit:"active"`
    Personality *string  `audit:"personality"`
    Actions     []Action `audit:"actions,label:Custom Actions"`
    Tags        []string `audit:"tags"`
}

type Action struct {
    Name        string `audit:"name,identity"`
    Description string `audit:"description"`
    Enabled     bool   `audit:"enabled"`
}
```

Changing the AI model, setting a personality (nil to value), modifying actions, and adding a new action:

```json
{
  "entityType": "Agent",
  "entityId": "agt-001",
  "entityName": "Support Bot",
  "changes": [
    {
      "action": "update",
      "path": ["aiModel"],
      "label": "AI Model",
      "oldValue": "claude-3-sonnet",
      "newValue": "claude-4-sonnet",
      "description": "AI Model changed from claude-3-sonnet to claude-4-sonnet"
    },
    {
      "action": "update",
      "path": ["personality"],
      "label": "Personality",
      "oldValue": null,
      "newValue": "Friendly and professional",
      "description": "Personality changed from <nil> to Friendly and professional"
    },
    {
      "action": "update",
      "path": ["actions", "Transfer", "enabled"],
      "label": "Enabled",
      "oldValue": true,
      "newValue": false,
      "description": "Enabled changed from true to false"
    },
    {
      "action": "update",
      "path": ["actions", "Lookup", "description"],
      "label": "Description",
      "oldValue": "Look up account info",
      "newValue": "Look up account details",
      "description": "Description changed from Look up account info to Look up account details"
    },
    {
      "action": "create",
      "path": ["actions", "Escalate", "name"],
      "label": "Custom Actions",
      "oldValue": null,
      "newValue": "Escalate",
      "description": "Custom Actions set to Escalate"
    },
    {
      "action": "create",
      "path": ["actions", "Escalate", "description"],
      "label": "Custom Actions",
      "oldValue": null,
      "newValue": "Escalate to supervisor",
      "description": "Custom Actions set to Escalate to supervisor"
    },
    {
      "action": "create",
      "path": ["actions", "Escalate", "enabled"],
      "label": "Custom Actions",
      "oldValue": null,
      "newValue": true,
      "description": "Custom Actions set to true"
    },
    {
      "action": "update",
      "path": ["tags", "1"],
      "label": "Tags",
      "oldValue": "tier-1",
      "newValue": "tier-2",
      "description": "Tags changed from tier-1 to tier-2"
    }
  ],
  "summary": "3 created, 5 updated",
  "changeCount": 8,
  "generatedAt": "2025-06-15T14:35:00Z",
  "generatedBy": "admin@example.com"
}
```

Note how actions are matched by `name` (the `identity` field) rather than by slice position -- reordering elements does not produce false diffs.

## Backward Compatibility

Structs using `diff:"..."` tags from r3labs/diff continue to work. The library checks `audit:"..."` first, then falls back to `diff:"..."`.

## Full Documentation

See [USAGE.md](USAGE.md) for comprehensive tag examples covering all features.

## License

MPL-2.0 (same as r3labs/diff)

## Credits

Forked from [r3labs/diff](https://github.com/r3labs/diff) by r3labs.
