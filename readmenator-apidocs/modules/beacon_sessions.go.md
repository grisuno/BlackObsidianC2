# `beacon_sessions.go`

> Source: [beacon_sessions.go:1](../../beacon_sessions.go#L1) | language `go` | coverage 0.0% | [API index](../index.md)

## Contents

- **Structs:** [`BeaconSessionStore`](#beaconsessionstore)
- **Functions:** [`NewBeaconSessionStore`](#newbeaconsessionstore), [`Create`](#create), [`Keys`](#keys), [`BindClient`](#bindclient), [`SealToBeacon`](#sealtobeacon), [`OpenFromBeacon`](#openfrombeacon), [`Drop`](#drop), [`EncodeHandshakeResponse`](#encodehandshakeresponse), [`BeaconNewCounter`](#beaconnewcounter)

## Call Graph

Solid arrows stay in this module, dashed arrows leave it.

```mermaid
flowchart LR
    n_beacon_sessions_go__Create(["Create"])
    n_crypto_go__NewBeaconReplayWindow["crypto.NewBeaconReplayWindow"]
    n_beacon_sessions_go__SealToBeacon(["SealToBeacon"])
    n_crypto_go__BeaconSealFrame["crypto.BeaconSealFrame"]
    n_beacon_sessions_go__OpenFromBeacon(["OpenFromBeacon"])
    n_crypto_go__BeaconOpenFrame["crypto.BeaconOpenFrame"]
    n_beacon_sessions_go__Create -.-> n_crypto_go__NewBeaconReplayWindow
    n_beacon_sessions_go__SealToBeacon -.-> n_crypto_go__BeaconSealFrame
    n_beacon_sessions_go__OpenFromBeacon -.-> n_crypto_go__BeaconOpenFrame
```

## Structs

<a id="beaconsessionstore"></a>

### `BeaconSessionStore`

`struct` | [beacon_sessions.go:29](../../beacon_sessions.go#L29)

```go
type BeaconSessionStore struct
```

---

## Functions

<a id="newbeaconsessionstore"></a>

### `NewBeaconSessionStore`

`function` | [beacon_sessions.go:34](../../beacon_sessions.go#L34)

```go
func NewBeaconSessionStore() *BeaconSessionStore
```

**Returns:** `*BeaconSessionStore`

---

<a id="create"></a>

### `Create`

`function` | [beacon_sessions.go:46](../../beacon_sessions.go#L46)

```go
func (s *BeaconSessionStore) Create(
```

**Returns:** `(s *BeaconSessionStore)`

*Calls:* [`NewBeaconReplayWindow`](crypto.go.md#newbeaconreplaywindow)

---

<a id="keys"></a>

### `Keys`

`function` | [beacon_sessions.go:94](../../beacon_sessions.go#L94)

```go
func (s *BeaconSessionStore) Keys(
```

**Returns:** `(s *BeaconSessionStore)`

---

<a id="bindclient"></a>

### `BindClient`

`function` | [beacon_sessions.go:102](../../beacon_sessions.go#L102)

```go
func (s *BeaconSessionStore) BindClient(
```

**Returns:** `(s *BeaconSessionStore)`

---

<a id="sealtobeacon"></a>

### `SealToBeacon`

`function` | [beacon_sessions.go:119](../../beacon_sessions.go#L119)

```go
func (s *BeaconSessionStore) SealToBeacon(
```

**Returns:** `(s *BeaconSessionStore)`

*Calls:* [`BeaconSealFrame`](crypto.go.md#beaconsealframe)

---

<a id="openfrombeacon"></a>

### `OpenFromBeacon`

`function` | [beacon_sessions.go:130](../../beacon_sessions.go#L130)

```go
func (s *BeaconSessionStore) OpenFromBeacon(
```

**Returns:** `(s *BeaconSessionStore)`

*Calls:* [`BeaconOpenFrame`](crypto.go.md#beaconopenframe)

---

<a id="drop"></a>

### `Drop`

`function` | [beacon_sessions.go:140](../../beacon_sessions.go#L140)

```go
func (s *BeaconSessionStore) Drop(
```

**Returns:** `(s *BeaconSessionStore)`

---

<a id="encodehandshakeresponse"></a>

### `EncodeHandshakeResponse`

`function` | [beacon_sessions.go:146](../../beacon_sessions.go#L146)

```go
func EncodeHandshakeResponse(reply []byte, sessionID string) map[string]any
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `reply` | `[]byte` |  |  |
| `sessionID` | `string` |  |  |

**Returns:** `map[string]any`

*Called by:* [`HandleBeaconHandshake`](handlers.go.md#handlebeaconhandshake)

---

<a id="beaconnewcounter"></a>

### `BeaconNewCounter`

`function` | [beacon_sessions.go:155](../../beacon_sessions.go#L155)

```go
func BeaconNewCounter() (uint64, error)
```

**Returns:** `(uint64, error)`

---
