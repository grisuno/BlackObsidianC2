# `web/js/dashboard.js`

> Source: [web/js/dashboard.js:1](../../web/js/dashboard.js#L1) | language `js` | coverage 0.0% | [API index](../index.md)

## Contents

- **Functions:** [`loadDashboard`](#loaddashboard), [`loadImplantsList`](#loadimplantslist), [`openTerminal`](#openterminal), [`logout`](#logout)

## Call Graph

Solid arrows stay in this module, dashed arrows leave it.

```mermaid
flowchart LR
    n_web_js_dashboard_js__loadDashboard(["loadDashboard"])
    n_web_js_dashboard_js__loadImplantsList(["loadImplantsList"])
    n_web_js_dashboard_js__openTerminal(["openTerminal"])
    n_web_js_dashboard_js__loadDashboard --> n_web_js_dashboard_js__loadImplantsList
    n_web_js_dashboard_js__loadImplantsList --> n_web_js_dashboard_js__openTerminal
```

## Functions

<a id="loaddashboard"></a>

### `loadDashboard`

`function` `async` | [web/js/dashboard.js:10](../../web/js/dashboard.js#L10)

```javascript
async function loadDashboard()
```

*Calls:* [`loadImplantsList`](#loadimplantslist)

---

<a id="loadimplantslist"></a>

### `loadImplantsList`

`function` `async` | [web/js/dashboard.js:36](../../web/js/dashboard.js#L36)

```javascript
async function loadImplantsList(clients)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `clients` |  |  |  |

*Calls:* [`openTerminal`](#openterminal)

*Called by:* [`loadDashboard`](#loaddashboard)

---

<a id="openterminal"></a>

### `openTerminal`

`function` | [web/js/dashboard.js:62](../../web/js/dashboard.js#L62)

```javascript
function openTerminal(clientId)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `clientId` |  |  |  |

*Called by:* [`loadImplantsList`](#loadimplantslist)

---

<a id="logout"></a>

### `logout`

`function` | [web/js/dashboard.js:66](../../web/js/dashboard.js#L66)

```javascript
function logout()
```

---
