# `handlers.go`

> Source: [handlers.go:1](../../handlers.go#L1) | language `go` | coverage 0.0% | [API index](../index.md)

## Contents

- **Functions:** [`RegisterC2Routes`](#registerc2routes), [`HandleBeaconHandshake`](#handlebeaconhandshake), [`HandleLazyBeaconPoll`](#handlelazybeaconpoll), [`HandleLazyBeaconReport`](#handlelazybeaconreport), [`HandleLogin`](#handlelogin), [`HandleGetConnectedClients`](#handlegetconnectedclients), [`HandleIssueCommandLegacy`](#handleissuecommandlegacy), [`HandleIssueCommand`](#handleissuecommand), [`HandleListClients`](#handlelistclients), [`HandleGetResults`](#handlegetresults)

## Call Graph

Solid arrows stay in this module, dashed arrows leave it.

```mermaid
flowchart LR
    n_handlers_go__RegisterC2Routes(["RegisterC2Routes"])
    n_handlers_go__HandleBeaconHandshake(["HandleBeaconHandshake"])
    n_handlers_go__HandleGetConnectedClients(["HandleGetConnectedClients"])
    n_handlers_go__HandleGetResults(["HandleGetResults"])
    n_handlers_go__HandleIssueCommand(["HandleIssueCommand"])
    n_handlers_go__HandleIssueCommandLegacy(["HandleIssueCommandLegacy"])
    n_handlers_go__HandleLazyBeaconPoll(["HandleLazyBeaconPoll"])
    n_handlers_go__HandleLazyBeaconReport(["HandleLazyBeaconReport"])
    n_handlers_go__HandleListClients(["HandleListClients"])
    n_handlers_go__HandleLogin(["HandleLogin"])
    n_beacon_sessions_go__EncodeHandshakeResponse["beacon_sessions.EncodeHandshakeResponse"]
    n_handlers_go__RegisterC2Routes --> n_handlers_go__HandleBeaconHandshake
    n_handlers_go__RegisterC2Routes --> n_handlers_go__HandleGetConnectedClients
    n_handlers_go__RegisterC2Routes --> n_handlers_go__HandleGetResults
    n_handlers_go__RegisterC2Routes --> n_handlers_go__HandleIssueCommand
    n_handlers_go__RegisterC2Routes --> n_handlers_go__HandleIssueCommandLegacy
    n_handlers_go__RegisterC2Routes --> n_handlers_go__HandleLazyBeaconPoll
    n_handlers_go__RegisterC2Routes --> n_handlers_go__HandleLazyBeaconReport
    n_handlers_go__RegisterC2Routes --> n_handlers_go__HandleListClients
    n_handlers_go__RegisterC2Routes --> n_handlers_go__HandleLogin
    n_handlers_go__HandleBeaconHandshake -.-> n_beacon_sessions_go__EncodeHandshakeResponse
```

## Functions

<a id="registerc2routes"></a>

### `RegisterC2Routes`

`function` | [handlers.go:46](../../handlers.go#L46)

```go
func RegisterC2Routes(se *core.ServeEvent, app *pocketbase.PocketBase)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `se` | `*core.ServeEvent` |  |  |
| `app` | `*pocketbase.PocketBase` |  |  |

*Calls:* [`HandleBeaconHandshake`](#handlebeaconhandshake), [`HandleGetConnectedClients`](#handlegetconnectedclients), [`HandleGetResults`](#handlegetresults), [`HandleIssueCommand`](#handleissuecommand), [`HandleIssueCommandLegacy`](#handleissuecommandlegacy), [`HandleLazyBeaconPoll`](#handlelazybeaconpoll), [`HandleLazyBeaconReport`](#handlelazybeaconreport), [`HandleListClients`](#handlelistclients), [`HandleLogin`](#handlelogin)

---

<a id="handlebeaconhandshake"></a>

### `HandleBeaconHandshake`

`function` | [handlers.go:87](../../handlers.go#L87)

```go
func HandleBeaconHandshake(e *core.RequestEvent, app *pocketbase.PocketBase) error
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `e` | `*core.RequestEvent` |  |  |
| `app` | `*pocketbase.PocketBase` |  |  |

**Returns:** `error`

*Calls:* [`EncodeHandshakeResponse`](beacon_sessions.go.md#encodehandshakeresponse)

*Called by:* [`RegisterC2Routes`](#registerc2routes)

---

<a id="handlelazybeaconpoll"></a>

### `HandleLazyBeaconPoll`

`function` | [handlers.go:111](../../handlers.go#L111)

```go
func HandleLazyBeaconPoll(e *core.RequestEvent, app *pocketbase.PocketBase) error
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `e` | `*core.RequestEvent` |  |  |
| `app` | `*pocketbase.PocketBase` |  |  |

**Returns:** `error`

*Called by:* [`RegisterC2Routes`](#registerc2routes)

---

<a id="handlelazybeaconreport"></a>

### `HandleLazyBeaconReport`

`function` | [handlers.go:139](../../handlers.go#L139)

```go
func HandleLazyBeaconReport(e *core.RequestEvent, app *pocketbase.PocketBase) error
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `e` | `*core.RequestEvent` |  |  |
| `app` | `*pocketbase.PocketBase` |  |  |

**Returns:** `error`

*Called by:* [`RegisterC2Routes`](#registerc2routes)

---

<a id="handlelogin"></a>

### `HandleLogin`

`function` | [handlers.go:270](../../handlers.go#L270)

```go
func HandleLogin(e *core.RequestEvent, app *pocketbase.PocketBase) error
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `e` | `*core.RequestEvent` |  |  |
| `app` | `*pocketbase.PocketBase` |  |  |

**Returns:** `error`

*Called by:* [`RegisterC2Routes`](#registerc2routes)

---

<a id="handlegetconnectedclients"></a>

### `HandleGetConnectedClients`

`function` | [handlers.go:298](../../handlers.go#L298)

```go
func HandleGetConnectedClients(e *core.RequestEvent, app *pocketbase.PocketBase) error
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `e` | `*core.RequestEvent` |  |  |
| `app` | `*pocketbase.PocketBase` |  |  |

**Returns:** `error`

*Called by:* [`RegisterC2Routes`](#registerc2routes)

---

<a id="handleissuecommandlegacy"></a>

### `HandleIssueCommandLegacy`

`function` | [handlers.go:318](../../handlers.go#L318)

```go
func HandleIssueCommandLegacy(e *core.RequestEvent, app *pocketbase.PocketBase) error
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `e` | `*core.RequestEvent` |  |  |
| `app` | `*pocketbase.PocketBase` |  |  |

**Returns:** `error`

*Called by:* [`RegisterC2Routes`](#registerc2routes)

---

<a id="handleissuecommand"></a>

### `HandleIssueCommand`

`function` | [handlers.go:327](../../handlers.go#L327)

```go
func HandleIssueCommand(e *core.RequestEvent, app *pocketbase.PocketBase) error
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `e` | `*core.RequestEvent` |  |  |
| `app` | `*pocketbase.PocketBase` |  |  |

**Returns:** `error`

*Called by:* [`RegisterC2Routes`](#registerc2routes)

---

<a id="handlelistclients"></a>

### `HandleListClients`

`function` | [handlers.go:403](../../handlers.go#L403)

```go
func HandleListClients(e *core.RequestEvent, app *pocketbase.PocketBase) error
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `e` | `*core.RequestEvent` |  |  |
| `app` | `*pocketbase.PocketBase` |  |  |

**Returns:** `error`

*Called by:* [`RegisterC2Routes`](#registerc2routes)

---

<a id="handlegetresults"></a>

### `HandleGetResults`

`function` | [handlers.go:425](../../handlers.go#L425)

```go
func HandleGetResults(e *core.RequestEvent, app *pocketbase.PocketBase) error
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `e` | `*core.RequestEvent` |  |  |
| `app` | `*pocketbase.PocketBase` |  |  |

**Returns:** `error`

*Called by:* [`RegisterC2Routes`](#registerc2routes)

---
