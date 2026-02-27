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

## Backward Compatibility

Structs using `diff:"..."` tags from r3labs/diff continue to work. The library checks `audit:"..."` first, then falls back to `diff:"..."`.

## Full Documentation

See [USAGE.md](USAGE.md) for comprehensive tag examples covering all features.

## License

MPL-2.0 (same as r3labs/diff)

## Credits

Forked from [r3labs/diff](https://github.com/r3labs/diff) by r3labs.
