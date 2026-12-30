# `crypto.go`

> Source: [crypto.go:1](../../crypto.go#L1) | language `go` | coverage 0.0% | [API index](../index.md)

## Contents

- **Structs:** [`BeaconSessionKeys`](#beaconsessionkeys), [`BeaconHybridResponder`](#beaconhybridresponder), [`BeaconReplayWindow`](#beaconreplaywindow)
- **Functions:** [`Respond`](#respond), [`BeaconSealFrame`](#beaconsealframe), [`NewBeaconReplayWindow`](#newbeaconreplaywindow), [`Accepts`](#accepts), [`Remember`](#remember), [`BeaconOpenFrame`](#beaconopenframe)

## Type Diagram

```mermaid
classDiagram
    direction LR
    class BeaconSessionKeys
    <<struct>> BeaconSessionKeys
    class BeaconHybridResponder
    <<struct>> BeaconHybridResponder
    class BeaconReplayWindow
    <<struct>> BeaconReplayWindow
```

## Structs

<a id="beaconsessionkeys"></a>

### `BeaconSessionKeys`

`struct` | [crypto.go:43](../../crypto.go#L43)

```go
type BeaconSessionKeys struct
```

---

<a id="beaconhybridresponder"></a>

### `BeaconHybridResponder`

`struct` | [crypto.go:49](../../crypto.go#L49)

```go
type BeaconHybridResponder struct{}
```

---

<a id="beaconreplaywindow"></a>

### `BeaconReplayWindow`

`struct` | [crypto.go:179](../../crypto.go#L179)

```go
type BeaconReplayWindow struct
```

---

## Functions

<a id="respond"></a>

### `Respond`

`function` | [crypto.go:58](../../crypto.go#L58)

```go
func (r *BeaconHybridResponder) Respond(
```

**Returns:** `(r *BeaconHybrid`

---

<a id="beaconsealframe"></a>

### `BeaconSealFrame`

`function` | [crypto.go:152](../../crypto.go#L152)

```go
func BeaconSealFrame(keys *BeaconSessionKeys, direction byte, counter uint64, plaintext, aad []byte) ([]byte, error)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `keys` | `*BeaconSessionKeys` |  |  |
| `direction` | `byte` |  |  |
| `counter` | `uint64` |  |  |
| `plaintext` |  |  |  |
| `aad` | `[]byte` |  |  |

**Returns:** `([]byte, error)`

*Called by:* [`SealToBeacon`](beacon_sessions.go.md#sealtobeacon)

---

<a id="newbeaconreplaywindow"></a>

### `NewBeaconReplayWindow`

`function` | [crypto.go:185](../../crypto.go#L185)

```go
func NewBeaconReplayWindow(size uint64) *BeaconReplayWindow
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `size` | `uint64` |  |  |

**Returns:** `*BeaconReplayWindow`

*Called by:* [`Create`](beacon_sessions.go.md#create)

---

<a id="accepts"></a>

### `Accepts`

`function` | [crypto.go:192](../../crypto.go#L192)

```go
func (w *BeaconReplayWindow) Accepts(
```

**Returns:** `(w *BeaconReplayWindow)`

---

<a id="remember"></a>

### `Remember`

`function` | [crypto.go:206](../../crypto.go#L206)

```go
func (w *BeaconReplayWindow) Remember(
```

**Returns:** `(w *BeaconReplayWindow)`

---

<a id="beaconopenframe"></a>

### `BeaconOpenFrame`

`function` | [crypto.go:227](../../crypto.go#L227)

```go
func BeaconOpenFrame(keys *BeaconSessionKeys, direction byte, frame, aad []byte, replay *BeaconReplayWindow) ([]byte, error)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `keys` | `*BeaconSessionKeys` |  |  |
| `direction` | `byte` |  |  |
| `frame` |  |  |  |
| `aad` | `[]byte` |  |  |
| `replay` | `*BeaconReplayWindow` |  |  |

**Returns:** `([]byte, error)`

*Called by:* [`OpenFromBeacon`](beacon_sessions.go.md#openfrombeacon)

---
