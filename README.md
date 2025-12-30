# Challenge Registration Refactoring

## Overview

This project refactors the existing **challenge / collector registration
and validation system** to remove implicit `init()`-based wiring,
eliminate stringly-typed access, and introduce a **type-safe, explicit,
and testable architecture**.

The goal is to make the system:

-   **Deterministic at startup**
-   **Safe to refactor**
-   **IDE-friendly** (autocomplete, compile-time checks)
-   **Extensible** for future challenges, collectors, and tenants

------------------------------------------------------------------------

## Background

The system consists of two related concepts:

### Challenges

-   **Purpose:** Detect bots or automation
-   **Output:** `bool`
-   **Examples:**
    -   `navigator_webdriver`
    -   `phantom_check`

### Collectors

-   **Purpose:** Collect browser / environment data
-   **Output:** Structured objects
-   **Examples:**
    -   `screen_data`
    -   `navigator_data`
    -   `performance_data`

Both challenges and collectors are:

-   Registered at startup
-   Obfuscated per session (static ID → dynamic ID)
-   Validated using mappings stored in `ChallengeDetails`

------------------------------------------------------------------------

## Original Problems

### 1. Implicit `init()` Registration

-   Registration order depended on Go package load order
-   Hard to reason about and test
-   Not visible or explicit in `main.go`

### 2. String-Based Access Everywhere

-   `"screen_data"`, `"orientation.type"` scattered throughout the
    codebase
-   No compile-time safety
-   Typos only fail at runtime

### 3. No Structured Access to Nested Fields

-   Nested JSON fields accessed via fragile string paths
-   No IDE discoverability
-   High refactoring risk

### 4. Validation Logic Coupled to Strings

-   Hard to refactor safely
-   Difficult to extend without breaking behavior

------------------------------------------------------------------------

## What Was Implemented

### 1. Explicit Registration

All `init()` functions were removed and replaced with **explicit
registration calls**.

``` go
challenge_registry.RegisterAllChallenges()
collector_registry.RegisterAllCollectors()
```

------------------------------------------------------------------------

### 2. Type-Safe IDs

Strongly typed identifiers were introduced under `ids/`:

-   `ids.ChallengeID`
-   `ids.CollectorID`
-   `ids.FieldID`

``` go
accessor.IsBotDetected(ids.ChallengeNavigatorWebdriver)
accessor.GetField(ids.CollectorScreen, ids.Screen.Width())
```

------------------------------------------------------------------------

### 3. Hierarchical Field Accessors

``` go
ids.Screen.Width()              // "width"
ids.Screen.Orientation().Type() // "orientation.type"
ids.Navigator.Plugins().Parent()
```

Benefits: 
- IDE autocomplete 
- Discoverable API 
- Safe refactoring

------------------------------------------------------------------------

### 4. FieldAccessor

``` go
accessor := NewFieldAccessor(payload, challenge)
```

Public API:

``` go
IsBotDetected(id ids.ChallengeID) bool
GetField(collector ids.CollectorID, field ids.FieldID) (any, bool)
```

------------------------------------------------------------------------

### 5. Feature Flag Compatibility

Existing helpers remain compatible via `.String()` on IDs.

------------------------------------------------------------------------

### 6. Tests

``` bash
go test ./...
```

Covers: - Bot detection - Simple & nested fields - Missing fields -
Array fields

------------------------------------------------------------------------

## Tradeoffs

-  `GetField` returns `any` to preserve compatibility with dynamic, partially-typed browser payloads
-   Array traversal is caller-driven
-   No generics (by design)

------------------------------------------------------------------------

## Next Steps

-   Typed helpers (`GetString`, `GetInt`, `GetBool`)
-   Optional `GetFieldAs[T]`
-   Auto-generate field IDs
-   Integrate feature flags into execution
-   Add benchmarks

------------------------------------------------------------------------

## Result

✔ Deterministic startup\
✔ Type safety\
✔ IDE-friendly\
✔ Refactor-safe\
✔ Backward compatible\
✔ Extensible
