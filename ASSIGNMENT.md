# Challenge Registration Refactoring

## What You'll Do

We need to clean up how challenges get registered and accessed. Right now it's a mess of string literals and `init()` magic. Your job:

1. Kill the `init()` pattern - use explicit registration instead
2. Add type-safe IDs (no more `"navigator_webdriver"` strings everywhere)
3. Build hierarchical field accessors that match the JSON structure
4. Wire up feature flags so we can toggle challenges per tenant
5. Create a proper accessor for validation that doesn't rely on strings

---

## Background

### Challenges vs Collectors

We have two things that look similar but do different jobs:

| Type | What it does | Returns |
|------|--------------|---------|
| Challenge | Detects bots | `true`/`false` |
| Collector | Grabs browser data | Objects (screen size, plugins, etc.) |

Both get registered the same way and go through the same pipeline.

### The Flow

```text
1. Server starts → init() registers everything to a singleton

2. Client hits /script → we grab all challenges, give each one a random ID:
   "navigator_webdriver" becomes "a1b2c3d4" for this session

3. Generate JS using the random IDs

4. Browser runs the JS, sends back results keyed by random IDs

5. Validation → we map random IDs back to real names, check results
```

The `ChallengeKeys` struct holds the mapping between real IDs and random ones.

### Where Mappings Live

There are two places that deal with field information:

| Location | Purpose | When Created |
|----------|---------|--------------|
| `Collector.Fields` (registry) | Documents what fields a collector returns | App startup |
| `ChallengeDetails.FieldMappings` (session) | Maps obfuscated names → real names | Per request |

The registry's `Fields` list is just metadata. The actual obfuscation happens per-session in `ChallengeDetails.FieldMappings`.

---

## The Payload

Browser sends back something like this (everything obfuscated):

```json
{
    "a1b2c3d4": false,
    "e5f6g7h8": true,
    "x9y8z7w6": {
        "kj82nx": 1920,
        "pm47ql": 1080,
        "hy61wr": {
            "cx28df": "landscape-primary",
            "bg95mk": 0
        }
    }
}
```

We have two mappings to decode this:

**ChallengeKeys** - maps the top-level IDs:
```text
a1b2c3d4 → navigator_webdriver
x9y8z7w6 → screen_data
```

**FieldMappings** - maps field names inside each collector:
```go
"screen_data": {
    "kj82nx": "width",
    "pm47ql": "height",
    "hy61wr": "orientation",
    "cx28df": "orientation.type",
}
```

After decoding:
```json
{
    "navigator_webdriver": false,
    "screen_data": {
        "width": 1920,
        "height": 1080,
        "orientation": {
            "type": "landscape-primary"
        }
    }
}
```

---

## What We Want

Instead of this garbage:

```go
result, _ := task.GetCollectorField("screen_data", "orientation.type")
```

We want:

```go
accessor := NewFieldAccessor(payload, challenge)

if accessor.IsBotDetected(ids.ChallengeNavigatorWebdriver) {
    // block
}

width, _ := accessor.GetField(ids.CollectorScreen, ids.Screen.Width())
orientationType, _ := accessor.GetField(ids.CollectorScreen, ids.Screen.Orientation().Type())
```

IDE autocomplete, compile-time checks, no typos.

---

## Project Layout

```text
.
├── ASSIGNMENT.md
├── go.mod
├── main.go                          # run this to see current behavior
├── internal/
│   ├── challenge_registry/
│   │   ├── registry.go              # the singleton
│   │   ├── builder.go               # fluent builder
│   │   ├── feature_flags.go         # provided - just use it
│   │   ├── register.go              # TODO stub - fill this in
│   │   ├── automation.go            # has init() - refactor this
│   │   └── brotector.go             # has init() - refactor this
│   └── collector_registry/
│       ├── registry.go
│       ├── builder.go
│       ├── register.go              # TODO stub - fill this in
│       ├── screen.go                # has init() - refactor this
│       ├── navigator.go             # has init() - refactor this
│       └── performance.go           # has init() - refactor this
├── pkg/
│   ├── models/
│   │   ├── challenge.go             # ChallengeKey, ChallengeDetails
│   │   └── payload.go               # payload type
│   └── valengine/valtask/
│       ├── task.go                  # current string-based impl
│       └── field_access.go          # implement the new accessor here
└── ids/                             # implement these
    ├── challenge_ids.go
    ├── collector_ids.go
    └── field_ids.go
```

---

## Requirements

### 1. No More init()

Before:
```go
func init() {
    NewRegistryBuilder().AddBuilder(...).RegisterAll()
}
```

After:
```go
func RegisterAutomationChallenges() {
    NewRegistryBuilder().AddBuilder(...).RegisterAll()
}
```

Then update `main.go` to call the registration functions explicitly:
```go
func main() {
    // Explicit registration (replaces init() magic)
    challenge_registry.RegisterAllChallenges()
    collector_registry.RegisterAllCollectors()
    
    // ... rest of main
}
```

### 2. Type-Safe IDs

Before:
```go
registry.GetChallenge("navigator_webdriver")
```

After:
```go
registry.GetChallenge(ids.ChallengeNavigatorWebdriver)
```

### 3. Hierarchical Field Access

This is the interesting part. Design structs that mirror the JSON:

```go
ids.Screen.Width()                     // "width"
ids.Screen.Orientation().Type()        // "orientation.type"
ids.Performance.Timing().DomComplete() // "timing.domComplete"
ids.Navigator.Plugins().Name()         // "name" (for array items)
```

### 4. Feature Flags

We've provided `IsChallengeEnabledForTenant()` - just use it:

```go
if challenge_registry.IsChallengeEnabledForTenant(ids.ChallengeNavigatorWebdriver.String(), tenantFlags) {
    // run this challenge
}
```

---

## Deliverables

- [ ] `ids/challenge_ids.go` - type-safe challenge IDs
- [ ] `ids/collector_ids.go` - type-safe collector IDs
- [ ] `ids/field_ids.go` - hierarchical field accessors
- [ ] `internal/challenge_registry/register.go` - implement `RegisterAllChallenges()`
- [ ] `internal/collector_registry/register.go` - implement `RegisterAllCollectors()`
- [ ] `pkg/valengine/valtask/field_access.go` - the new `FieldAccessor`
- [ ] Convert `init()` functions to named registration functions (e.g., `RegisterAutomationChallenges()`)
- [ ] Update `main.go` to call registration functions explicitly
- [ ] Tests for `FieldAccessor`

Bonus:
- [ ] Common interface for challenges/collectors
- [ ] Doc comments

---

## Example: Field ID Hierarchy

```go
package ids

type FieldID string

type ScreenFields struct{}

var Screen = ScreenFields{}

func (ScreenFields) Width() FieldID  { return "width" }
func (ScreenFields) Height() FieldID { return "height" }

func (ScreenFields) Orientation() ScreenOrientationFields {
    return ScreenOrientationFields{}
}

type ScreenOrientationFields struct{}

func (ScreenOrientationFields) Parent() FieldID { return "orientation" }
func (ScreenOrientationFields) Type() FieldID   { return "orientation.type" }
func (ScreenOrientationFields) Angle() FieldID  { return "orientation.angle" }
```

---

## Getting Started

1. Read the code
2. `go build ./...` to check it compiles
3. `go run main.go` to see what's there
4. Start with `ids/` - get the types right first
5. Build the FieldAccessor
6. Rip out the init() calls

---

## When You're Done

1. Tests pass
2. Short summary of what you did
3. Any tradeoffs you made
4. What you'd do next with more time

Questions? Ask. Don't guess.
