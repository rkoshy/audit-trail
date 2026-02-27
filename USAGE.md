# Usage Guide: audit-trail Struct Tags

This guide shows how to tag your Go structs for audit trail generation, from simple fields to complex nested structures.

## Tag Syntax

```
audit:"fieldname[,option1[,option2[,key:value]]]"
```

**First element** is always the JSON/path field name (or `-` to skip).
**Options** come after, comma-separated:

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

---

## Example 1: Simple Flat Struct

Basic struct with a few scalar fields. Auto-generated labels from CamelCase.

```go
type User struct {
    ID        int    `audit:"id,entityId"`
    Username  string `audit:"username,entityName"`
    Email     string `audit:"email"`
    Active    bool   `audit:"active"`
    LoginCount int   `audit:"loginCount"`
}

// Diff output:
// - Username changed from "alice" to "alice_v2"
// - Email changed from "alice@old.com" to "alice@new.com"
// - Active changed from true to false
```

**Notes:**
- `id` is tagged `entityId` — its value populates `AuditDiff.EntityID`
- `username` is tagged `entityName` — its value populates `AuditDiff.EntityName`
- Labels auto-generate: `loginCount` -> "Login Count"

---

## Example 2: Skipping Fields

Use `-` to exclude fields from audit (internal state, computed values, secrets).

```go
type Session struct {
    ID          string    `audit:"id"`
    UserID      int       `audit:"userId"`
    Token       string    `audit:"-"`                    // NEVER audit tokens
    Fingerprint string    `audit:"-"`                    // internal tracking
    CreatedAt   time.Time `audit:"createdAt,immutable"`  // ignore changes
    ExpiresAt   time.Time `audit:"expiresAt"`
}

// Only userId and expiresAt changes show up in diffs.
// Token, Fingerprint are invisible. CreatedAt changes are ignored.
```

---

## Example 3: Custom Labels

When CamelCase auto-labels aren't clear enough, use `label:`.

```go
type Agent struct {
    ID              int     `audit:"id,entityId"`
    Name            string  `audit:"name,entityName"`
    AIModel         string  `audit:"aiModel,label:AI Model"`
    MaxTurns        int     `audit:"maxTurns,label:Maximum Conversation Turns"`
    PromptPrefix    *string `audit:"promptPrefix,label:System Prompt Prefix"`
    MaxExecutionMs  int64   `audit:"maxExecutionMs,label:Max Execution Time (ms)"`
}

// Diff output:
// - AI Model changed from "claude-3" to "claude-4"
// - Maximum Conversation Turns changed from 15 to 25
```

---

## Example 4: Reference Fields (Foreign Keys)

Fields that reference other entities. The resolver translates IDs to display names.

```go
type Queue struct {
    ID          int    `audit:"id,entityId"`
    Name        string `audit:"name,entityName"`
    OwnerID     int    `audit:"ownerId,label:Owner,ref:user,display:email"`
    ManagerID   int    `audit:"managerId,label:Manager,ref:user,display:fullName"`
    LocationID  int    `audit:"locationId,label:Location,ref:location,display:name"`
}

// Without resolver:
//   Owner changed from 100 to 200
//
// With resolver registered for "user":
//   Owner changed from alice@example.com to bob@example.com
//
// With resolver registered for "location":
//   Location changed from "New York Office" to "London Office"
```

**Resolver setup:**
```go
auditor := audit.New(
    audit.WithResolverFunc("user", func(ctx context.Context, req audit.RefRequest) (map[any]string, error) {
        // Query users by IDs, return map[id]displayValue
        return db.GetUserEmails(ctx, req.IDs)
    }),
    audit.WithResolverFunc("location", func(ctx context.Context, req audit.RefRequest) (map[any]string, error) {
        return db.GetLocationNames(ctx, req.IDs)
    }),
)
```

---

## Example 5: Slices of Primitives

Simple slices (strings, ints) are compared by value, not position.

```go
type Queue struct {
    ID   int      `audit:"id,entityId"`
    Name string   `audit:"name,entityName"`
    Tags []string `audit:"tags"`
}

// Before: Tags = ["sales", "priority", "us-west"]
// After:  Tags = ["sales", "us-east", "premium"]
//
// Diff output:
// - Tags: "priority" removed
// - Tags: "us-west" removed
// - Tags: "us-east" added
// - Tags: "premium" added
```

---

## Example 6: Slices of Structs with Identity

Use `identity` on the slice element's key field to match by identity instead of position.

```go
type Agent struct {
    ID      int      `audit:"id,entityId"`
    Name    string   `audit:"name,entityName"`
    Actions []Action `audit:"actions,label:Custom Actions"`
}

type Action struct {
    Name        string `audit:"name,identity"`  // match elements by Name
    Description string `audit:"description"`
    Enabled     bool   `audit:"enabled"`
    ParamCount  int    `audit:"paramCount,label:Parameter Count"`
}

// Before: Actions = [{Name:"Transfer", Desc:"Transfer money", Enabled:true, Params:2},
//                     {Name:"GetBalance", Desc:"Get balance", Enabled:true, Params:1}]
//
// After:  Actions = [{Name:"GetBalance", Desc:"Get balance", Enabled:true, Params:1},
//                     {Name:"Transfer", Desc:"Transfer funds", Enabled:false, Params:3},
//                     {Name:"CheckStatus", Desc:"Check status", Enabled:true, Params:0}]
//
// Diff output (position-independent!):
// - Custom Actions > Transfer > Description changed from "Transfer money" to "Transfer funds"
// - Custom Actions > Transfer > Enabled changed from true to false
// - Custom Actions > Transfer > Parameter Count changed from 2 to 3
// - Custom Actions > CheckStatus added
//
// Note: GetBalance is unchanged (just moved position) -- NO false diff!
```

---

## Example 7: Nested Structs

Nested structs are automatically traversed. Labels cascade.

```go
type Agent struct {
    ID     int    `audit:"id,entityId"`
    Name   string `audit:"name,entityName"`
    Config AgentConfig `audit:"config,label:Configuration"`
}

type AgentConfig struct {
    AIModel      string            `audit:"aiModel,label:AI Model"`
    Temperature  float64           `audit:"temperature"`
    MaxTokens    int               `audit:"maxTokens,label:Max Tokens"`
    Persona      PersonaConfig     `audit:"persona"`
}

type PersonaConfig struct {
    Personality string `audit:"personality"`
    Background  string `audit:"background"`
    Goal        string `audit:"goal"`
}

// Diff output for deeply nested change:
// - Configuration > AI Model changed from "claude-3" to "claude-4"
// - Configuration > Persona > Goal changed from "Help with sales" to "Help with support"
```

---

## Example 8: Maps

Maps are diffed by key. Keys appear in the diff path.

```go
type Agent struct {
    ID              int                `audit:"id,entityId"`
    Name            string             `audit:"name,entityName"`
    ModelParameters map[string]any     `audit:"modelParameters,label:Model Parameters"`
    ChannelHints    map[string]string  `audit:"channelHints,label:Channel Hints"`
}

// Before: ModelParameters = {"temperature": 0.7, "topK": 5}
// After:  ModelParameters = {"temperature": 0.9, "topK": 5, "topP": 0.95}
//
// Diff output:
// - Model Parameters > temperature changed from 0.7 to 0.9
// - Model Parameters > topP set to 0.95
```

---

## Example 9: Pointer Fields

Pointer fields work transparently. `nil` to value is a create, value to `nil` is a delete.

```go
type Agent struct {
    ID           int     `audit:"id,entityId"`
    Name         string  `audit:"name,entityName"`
    Personality  *string `audit:"personality"`
    Background   *string `audit:"background"`
    PromptPrefix *string `audit:"promptPrefix,label:System Prompt Prefix"`
}

// Before: Personality = nil,     Background = ptr("Sales expert")
// After:  Personality = ptr("Friendly"), Background = nil
//
// Diff output:
// - Personality set to "Friendly"
// - Background removed (was "Sales expert")
```

---

## Example 10: Slice of Reference IDs

A slice where each element is a reference to another entity.

```go
type Queue struct {
    ID                     int      `audit:"id,entityId"`
    Name                   string   `audit:"name,entityName"`
    EnabledGlobalActionIDs []string `audit:"enabledGlobalActionIds,label:Global Actions,ref:globalAction,display:name"`
}

// Before: EnabledGlobalActionIDs = ["act-001", "act-002"]
// After:  EnabledGlobalActionIDs = ["act-001", "act-003"]
//
// Without resolver:
//   Global Actions: "act-002" removed
//   Global Actions: "act-003" added
//
// With resolver for "globalAction":
//   Global Actions: "Transfer to Agent" removed
//   Global Actions: "Check Account Balance" added
```

---

## Example 11: Complex Real-World Entity

Combining all features in a real-world agent model:

```go
type Agent struct {
    // Identity
    ID             string `audit:"id,entityId"`
    OrganizationID int64  `audit:"-"`   // internal, skip

    // Core config
    Name        string  `audit:"name,entityName"`
    Description string  `audit:"description"`
    Active      bool    `audit:"active"`
    AIModel     string  `audit:"aiModel,label:AI Model"`

    // Persona
    Personality *string `audit:"personality"`
    Background  *string `audit:"background"`
    Goal        *string `audit:"goal"`

    // References
    KnowledgeSets []KnowledgeSetRef `audit:"knowledgeSets,label:Knowledge Sets"`

    // Identity-based slices
    CustomActions []Action     `audit:"customActions,label:Custom Actions"`
    Exits         []Exit       `audit:"exits"`
    Scenarios     []Scenario   `audit:"scenarios"`
    Guardrails    []GuardrailRef `audit:"guardrails"`

    // Reference ID slices
    EnabledGlobalActionIDs []string `audit:"enabledGlobalActionIds,label:Global Actions,ref:globalAction,display:name"`
    EnabledOrgActionIDs    []string `audit:"enabledOrgActionIds,label:Org Actions,ref:orgAction,display:name"`

    // Maps
    ModelParameters map[string]any    `audit:"modelParameters,label:Model Parameters"`
    ChannelHints    map[string]string `audit:"channelHints,label:Channel Hints"`

    // Execution bounds
    MaxTurns         int           `audit:"maxTurns,label:Max Turns"`
    MaxExecutionTime time.Duration `audit:"maxExecutionTime,label:Max Execution Time"`

    // Audit metadata (skip from diff)
    CreatedByName     string     `audit:"-"`
    CreatedByUsername string     `audit:"-"`
    CreationTime      time.Time  `audit:"-"`
    ModifiedByName    *string    `audit:"-"`
    ModificationTime  *time.Time `audit:"-"`
    Deleted           bool       `audit:"-"`
}

type KnowledgeSetRef struct {
    KnowledgeSetID string `audit:"knowledgeSetId,identity,ref:knowledgeSet,display:name"`
    WhenToUse      string `audit:"whenToUse,label:When To Use"`
}

type Action struct {
    Name           string `audit:"name,identity"`
    Description    string `audit:"description"`
    WhenToUse      string `audit:"whenToUse,label:When To Use"`
    RequireConfirm bool   `audit:"requireConfirm,label:Requires Confirmation"`
    SOAOperationID int    `audit:"soaOperationId,label:SOA Operation,ref:soaOperation,display:name"`
    OnFailure      string `audit:"onFailure,label:On Failure"`
}

type Exit struct {
    Name        string `audit:"name,identity"`
    Description string `audit:"description"`
    IsDefault   bool   `audit:"isDefault,label:Default Exit"`
}

type Scenario struct {
    ID          string `audit:"id,identity"`
    Risk        string `audit:"risk"`
    Instruction string `audit:"instruction"`
    Severity    string `audit:"severity"`
}

type GuardrailRef struct {
    GuardrailID string `audit:"guardrailId,identity,ref:guardrail,display:name"`
}
```

**Example diff output with resolvers:**
```
Entity: Agent (ID: agt-001) - Sales Bot
Summary: 4 updated, 1 created, 1 deleted

Changes:
1. AI Model changed from claude-3-5-sonnet to claude-4-sonnet
2. Goal set to "Help customers with account inquiries"
3. Custom Actions > Transfer > Requires Confirmation changed from false to true
4. Custom Actions > Check Status added
5. Global Actions: "Transfer to Agent" removed
6. Knowledge Sets > Product FAQ > When To Use changed from "..." to "..."
```
